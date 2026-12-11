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
	"os"
	"os/signal"
	"path/filepath"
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
	Query   string `json:"query"`
	Total   int    `json:"total_in_ncbi"`
	Fetched int    `json:"fetched"`
	Error   string `json:"error,omitempty"`
}

type manifest struct {
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt time.Time  `json:"finished_at"`
	PerTerm    int        `json:"per_term_limit"`
	Terms      []termStat `json:"terms"`
}

func main() {
	orgs := flag.String("organisms", strings.Join(defaultOrganisms, ","), "comma-separated NCBI organism names")
	perTerm := flag.Int("per-term", 2000, "max records per organism (0 = all; careful, some have 100k+)")
	batch := flag.Int("batch", 200, "records per EFetch request")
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

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	enc := json.NewEncoder(w)

	m := manifest{StartedAt: time.Now().UTC(), PerTerm: *perTerm}
	seen := map[string]bool{}

	for _, org := range strings.Split(*orgs, ",") {
		org = strings.TrimSpace(org)
		if org == "" {
			continue
		}
		query := fmt.Sprintf("%q[Organism]", org)
		st := harvest(ctx, client, query, *perTerm, *batch, func(r biosample.Record) error {
			if seen[r.Accession] {
				return nil
			}
			seen[r.Accession] = true
			r.Query = org
			return enc.Encode(r)
		})
		log.Printf("%-24s total=%-8d fetched=%d %s", org, st.Total, st.Fetched, st.Error)
		m.Terms = append(m.Terms, st)
		if ctx.Err() != nil {
			break
		}
	}

	m.FinishedAt = time.Now().UTC()
	mf, _ := json.MarshalIndent(m, "", "  ")
	manPath := strings.TrimSuffix(*out, filepath.Ext(*out)) + ".manifest.json"
	if err := os.WriteFile(manPath, mf, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %d unique samples to %s, manifest %s", len(seen), *out, manPath)
}

func harvest(ctx context.Context, c *eutils.Client, query string, limit, batch int, emit func(biosample.Record) error) termStat {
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
