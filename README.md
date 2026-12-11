# How reusable is metagenome metadata in NCBI BioSample?

Public metagenomes are only useful to others if their samples say **what was
sampled, where and when**. The MIxS standard asks for exactly that
(`env_broad_scale`, `env_local_scale`, `env_medium`, `collection_date`,
`geo_loc_name`, `lat_lon`), but submitters type these fields by hand.
Curated resources such as Microbiome Datahub spend much of their effort
unifying this metadata.

This project measures the problem on a sample of BioSample records:

1. A Go harvester downloads BioSample records for eight metagenome types
   (human gut, mouse gut, human oral, soil, marine, freshwater, wastewater,
   sediment) through NCBI E-utilities.
2. A Python analysis maps free-text environment labels ("feces", "Stool",
   "faecal sample [ENVO:00002003]"...) to a small set of categories with
   auditable rules, checks the MIxS fields for presence and format, and counts
   how many samples survive every check.

**Main question:** what share of metagenome BioSamples has environment, date
and location metadata complete and clean enough to reuse without manual
curation?

## Results

> TODO after the first real run: paste the headline numbers from
> `results/summary.md` and embed the figure below.

![Funnel of metadata quality](results/funnel.png)

`results/` contains:

| file | what |
|---|---|
| `summary.md` | headline numbers, funnel and per-type table |
| `funnel.png` | main figure: how many samples pass each check |
| `completeness.png` | per-field completeness by metagenome type |
| `by_organism.csv` | the same as a table |
| `label_variety.csv` | how many spellings of `env_medium` end up in each category |
| `unmapped_labels.csv` | labels no rule matched, most frequent first |

## Run

Requires Go 1.22+ and Python 3.10+.

```bash
./run.sh                      # Linux / macOS
powershell -File run.ps1      # Windows
```

Both scripts accept harvester flags, e.g. `-per-term 500` for a quick run or
`-organisms "soil metagenome,marine metagenome"`. With an
NCBI API key (free, from your NCBI account settings) in
`NCBI_API_KEY` the harvester makes 9 instead of 3 requests per second.
The default (8 types × 2,000 records) takes a few minutes.

Tests, no network needed:

```bash
cd services/biosample-harvester && go test ./...
cd analysis/metadata-quality && python -m pytest
```

## Data

- Source: NCBI BioSample via E-utilities (`esearch` + `efetch`, `db=biosample`),
  query `"<type> metagenome"[Organism]`.
- `data/biosamples.jsonl.manifest.json` (written on each run) records the exact
  queries, how many records NCBI had and how many were fetched, and when.
- Raw data is not committed: it is re-created by `run.sh`.

## How it works

```
services/biosample-harvester/     Go, standard library only
  internal/eutils      E-utilities client: shared rate limit, retries on 429/5xx,
                       search history (WebEnv) for paging
  internal/biosample   streaming XML parser -> flat records with every attribute
  cmd/harvester        CLI: one query per metagenome type, JSONL + manifest
analysis/metadata-quality/        Python, pandas + matplotlib
  normalize.py         missing-value vocabulary, habitat rules, date/lat_lon checks
  analyze.py           per-sample table, funnel, figures, summary
```

The harvester is a rewrite of this repository's earlier PubMed ingestor
(`services/pubmed-ingestor`), reduced from a Kafka pipeline to a single CLI
because this question needs a reproducible file, not a stream.

Rules are deliberately a readable list of regular expressions rather than a
model: the goal is to measure messiness, so the cleaning must be easy to
check and to argue with. `unmapped_labels.csv` shows what the rules miss.

## Limitations

- **Sample, not census.** At most 2,000 records per type are taken in NCBI's default
  search order, which is not random, so some periods or submitters may be
  over-represented. Results describe this sample, not all of BioSample.
- **Organism name as ground truth is weak.** "Category agrees with organism
  name" only catches gross contradictions (soil metagenome labelled feces).
- **Rules are mine.** Category boundaries (is rumen content "gut content"?)
  are judgement calls; a different rule set gives somewhat different shares.
- **Format, not truth.** A valid `lat_lon` can still be the wrong place. The
  checks show that metadata is usable, not that it is correct.
- **Only BioSample.** Run-level metadata in SRA and project descriptions in
  BioProject are not used, and some submitters put the environment there.
- No ontology resolution: ENVO IDs are counted, not looked up or validated.
