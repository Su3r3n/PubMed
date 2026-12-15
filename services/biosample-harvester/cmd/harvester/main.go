// harvester downloads BioSample records for a set of metagenome organisms
// and writes them as JSON Lines, plus a manifest of what was asked and got.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"biosample_harvester/internal/biosample"
	"biosample_harvester/internal/eutils"
)

// Metagenome "organisms" are NCBI Taxonomy names for environmental samples.
// Several habitats are taken on purpose: the question is how consistently
// submitters describe the environment, which only shows across habitats.
var defaultOrganisms = []string{
	"human gut metagenome",
	"mouse gut metagenome",
	"human oral metagenome",
	"soil metagenome",
	"marine metagenome",
	"freshwater metagenome",
	"wastewater metagenome",
	"sediment metagenome",
}

type termStat struct {
	Query       string `json:"query"`
	Total       int    `json:"total_in_ncbi"`
	UIDsFetched int    `json:"uids_fetched"`
	UIDFile     string `json:"uid_file,omitempty"`
	Fetched     int    `json:"fetched"`
	Error       string `json:"error,omitempty"`
}

type manifest struct {
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt time.Time  `json:"finished_at"`
	PerTerm    int        `json:"per_term_limit"`
	Method     string     `json:"method"`
	Seed       int64      `json:"seed"`
	Terms      []termStat `json:"terms"`
}

func main() {
	orgs := flag.String("organisms", strings.Join(defaultOrganisms, ","), "comma-separated NCBI organism names")
	perTerm := flag.Int("per-term", 2000, "max records per organism (0 = all; careful, some have 100k+)")
	batch := flag.Int("batch", 200, "records per EFetch request")
	uidPage := flag.Int("uid-page", 10000, "UIDs per ESearch page when collecting full ID list")
	seed := flag.Int64("seed", 42, "random seed for uniform UID sampling (0 = take first N sequentially)")
	out := flag.String("out", "data/biosamples.jsonl", "output JSON Lines file")
	email := flag.String("email", os.Getenv("NCBI_EMAIL"), "contact email sent to NCBI (or NCBI_EMAIL)")
	flag.Parse()

	apiKey := os.Getenv("NCBI_API_KEY")
	rps := 3
	if apiKey != "" {
		rps = 9
	}
	client := eutils.NewClient(apiKey, "biosample-harvester", *email, rps)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dataDir := filepath.Dir(*out)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatal(err)
	}
	uidDir := filepath.Join(dataDir, "uids")
	if *seed != 0 {
		if err := os.MkdirAll(uidDir, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	enc := json.NewEncoder(w)

	method := "sequential"
	if *seed != 0 {
		method = "uniform_uid"
	}
	m := manifest{
		StartedAt: time.Now().UTC(),
		PerTerm:   *perTerm,
		Method:    method,
		Seed:      *seed,
	}
	seen := map[string]bool{}

	for i, org := range strings.Split(*orgs, ",") {
		org = strings.TrimSpace(org)
		if org == "" {
			continue
		}
		query := fmt.Sprintf("%q[Organism]", org)
		emit := func(r biosample.Record) error {
			if seen[r.Accession] {
				return nil
			}
			seen[r.Accession] = true
			r.Query = org
			return enc.Encode(r)
		}
		var st termStat
		if *seed == 0 {
			st = harvestSequential(ctx, client, query, *perTerm, *batch, emit)
		} else {
			st = harvestUniform(ctx, client, org, query, *perTerm, *batch, *uidPage, uidDir, *seed+int64(i), emit)
		}
		log.Printf("%-24s total=%-8d uids=%-8d fetched=%d %s", org, st.Total, st.UIDsFetched, st.Fetched, st.Error)
		m.Terms = append(m.Terms, st)
		if ctx.Err() != nil {
			break
		}
	}

	m.FinishedAt = time.Now().UTC()
	mf, _ := json.MarshalIndent(m, "", "  ")
	manPath := *out + ".manifest.json"
	if err := os.WriteFile(manPath, mf, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %d unique samples to %s, manifest %s", len(seen), *out, manPath)
}

// sampleIDs picks limit UIDs uniformly without replacement using seed
// (preserving original order), or returns the first limit UIDs when seed == 0.
func sampleIDs(uids []string, limit int, seed int64) []string {
	if limit <= 0 || limit >= len(uids) {
		out := make([]string, len(uids))
		copy(out, uids)
		return out
	}
	if seed == 0 {
		out := make([]string, limit)
		copy(out, uids[:limit])
		return out
	}
	idx := rand.New(rand.NewSource(seed)).Perm(len(uids))[:limit]
	sort.Ints(idx)
	out := make([]string, limit)
	for i, pos := range idx {
		out[i] = uids[pos]
	}
	return out
}

func harvestUniform(ctx context.Context, c *eutils.Client, org, query string, limit, batch, uidPage int, uidDir string, seed int64, emit func(biosample.Record) error) termStat {
	st := termStat{Query: query}
	if uidPage <= 0 {
		uidPage = 10000
	}
	var uids []string
	for start := 0; ; start += uidPage {
		res, err := c.SearchPage(ctx, "biosample", query, start, uidPage)
		if err != nil {
			st.Error = fmt.Sprintf("esearch at %d: %v", start, err)
			return st
		}
		st.Total = res.Count
		if len(res.IDs) == 0 {
			break
		}
		uids = append(uids, res.IDs...)
		if len(uids) >= res.Count {
			break
		}
	}
	st.UIDsFetched = len(uids)
	slug := strings.ReplaceAll(strings.ToLower(org), " ", "_")
	uidPath := filepath.Join(uidDir, slug+".txt")
	if err := os.WriteFile(uidPath, []byte(strings.Join(uids, "\n")+"\n"), 0o644); err != nil {
		st.Error = fmt.Sprintf("write uids: %v", err)
		return st
	}
	st.UIDFile = filepath.ToSlash(uidPath)
	log.Printf("%-24s collected %d/%d UIDs -> %s", org, len(uids), st.Total, st.UIDFile)

	chosen := sampleIDs(uids, limit, seed)
	for start := 0; start < len(chosen); start += batch {
		end := start + batch
		if end > len(chosen) {
			end = len(chosen)
		}
		body, err := c.FetchIDs(ctx, "biosample", chosen[start:end])
		if err != nil {
			st.Error = fmt.Sprintf("efetch batch %d: %v", start, err)
			return st
		}
		if _, err := biosample.Parse(bytes.NewReader(body), func(r biosample.Record) error {
			st.Fetched++
			return emit(r)
		}); err != nil {
			st.Error = fmt.Sprintf("parse batch %d: %v", start, err)
			return st
		}
	}
	return st
}

func harvestSequential(ctx context.Context, c *eutils.Client, query string, limit, batch int, emit func(biosample.Record) error) termStat {
	st := termStat{Query: query}
	h, err := c.Search(ctx, "biosample", query)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	st.Total = h.Count
	want := h.Count
	if limit > 0 && limit < want {
		want = limit
	}
	for start := 0; start < want; start += batch {
		size := batch
		if start+size > want {
			size = want - start
		}
		body, err := c.Fetch(ctx, "biosample", h, start, size)
		if err != nil {
			st.Error = fmt.Sprintf("at %d: %v", start, err)
			return st
		}
		n, err := biosample.Parse(bytes.NewReader(body), func(r biosample.Record) error {
			st.Fetched++
			return emit(r)
		})
		if err != nil {
			st.Error = fmt.Sprintf("at %d: %v", start, err)
			return st
		}
		if n == 0 {
			break
		}
	}
	return st
}
