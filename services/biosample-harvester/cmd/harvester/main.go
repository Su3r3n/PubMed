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
	Query   string `json:"query"`
	Total   int    `json:"total_in_ncbi"`
	Fetched int    `json:"fetched"`
	Error   string `json:"error,omitempty"`
}

type manifest struct {
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  time.Time  `json:"finished_at"`
	PerTerm     int        `json:"per_term_limit"`
	Sampling    string     `json:"sampling"`
	Seed        int64      `json:"seed"`
	SampleBlock int        `json:"sample_block,omitempty"`
	Terms       []termStat `json:"terms"`
}

func main() {
	orgs := flag.String("organisms", strings.Join(defaultOrganisms, ","), "comma-separated NCBI organism names")
	perTerm := flag.Int("per-term", 2000, "max records per organism (0 = all; careful, some have 100k+)")
	batch := flag.Int("batch", 200, "records per EFetch request")
	seed := flag.Int64("seed", 42, "random seed for block sampling across NCBI results (0 = take first N sequentially)")
	sampleBlock := flag.Int("sample-block", 25, "records per random block when -seed != 0")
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

	sampling := "sequential"
	blockMeta := 0
	if *seed != 0 {
		sampling = "random_blocks"
		blockMeta = *sampleBlock
	}
	m := manifest{
		StartedAt:   time.Now().UTC(),
		PerTerm:     *perTerm,
		Sampling:    sampling,
		Seed:        *seed,
		SampleBlock: blockMeta,
	}
	seen := map[string]bool{}

	for i, org := range strings.Split(*orgs, ",") {
		org = strings.TrimSpace(org)
		if org == "" {
			continue
		}
		termSeed := int64(0)
		if *seed != 0 {
			termSeed = *seed + int64(i)
		}
		query := fmt.Sprintf("%q[Organism]", org)
		st := harvest(ctx, client, query, *perTerm, *batch, *sampleBlock, termSeed, func(r biosample.Record) error {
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
	manPath := *out + ".manifest.json"
	if err := os.WriteFile(manPath, mf, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %d unique samples to %s, manifest %s", len(seen), *out, manPath)
}

type page struct {
	start int
	size  int
}

// planPages chooses which [start, start+size) slices of an NCBI search result
// to fetch. When seed != 0 and limit < total, it draws non-overlapping blocks
// uniformly across all available records so the sample is not biased toward
// the newest submissions.
func planPages(total, limit, batch, sampleBlock int, seed int64) []page {
	if total <= 0 || batch <= 0 {
		return nil
	}
	want := total
	if limit > 0 && limit < want {
		want = limit
	}
	if seed != 0 && want < total {
		blk := sampleBlock
		if blk <= 0 || blk > batch {
			blk = batch
		}
		if blk > want {
			blk = want
		}
		numBlocks := total / blk
		needBlocks := (want + blk - 1) / blk
		if needBlocks < numBlocks {
			perm := rand.New(rand.NewSource(seed)).Perm(numBlocks)[:needBlocks]
			sort.Ints(perm)
			pages := make([]page, 0, needBlocks)
			rem := want
			for _, b := range perm {
				sz := blk
				if sz > rem {
					sz = rem
				}
				pages = append(pages, page{start: b * blk, size: sz})
				rem -= sz
			}
			return pages
		}
	}
	pages := make([]page, 0, (want+batch-1)/batch)
	for start := 0; start < want; start += batch {
		sz := batch
		if start+sz > want {
			sz = want - start
		}
		pages = append(pages, page{start: start, size: sz})
	}
	return pages
}

func harvest(ctx context.Context, c *eutils.Client, query string, limit, batch, sampleBlock int, seed int64, emit func(biosample.Record) error) termStat {
	st := termStat{Query: query}
	h, err := c.Search(ctx, "biosample", query)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	st.Total = h.Count
	for _, pg := range planPages(h.Count, limit, batch, sampleBlock, seed) {
		body, err := c.Fetch(ctx, "biosample", h, pg.start, pg.size)
		if err != nil {
			st.Error = fmt.Sprintf("at %d: %v", pg.start, err)
			return st
		}
		n, err := biosample.Parse(bytes.NewReader(body), func(r biosample.Record) error {
			st.Fetched++
			return emit(r)
		})
		if err != nil {
			st.Error = fmt.Sprintf("at %d: %v", pg.start, err)
			return st
		}
		if n == 0 {
			break
		}
	}
	return st
}
