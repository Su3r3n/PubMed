# How reusable is metagenome metadata in NCBI BioSample?

[![CI](https://github.com/Su3r3n/pubmed/actions/workflows/ci.yml/badge.svg?branch=biosample-harvester)](https://github.com/Su3r3n/pubmed/actions/workflows/ci.yml)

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

> TODO after manual verification of `results/manual_audit_30.csv`: paste the
> headline numbers from `results/summary.md`, audit accuracy, and embed the figures.

`results/` contains:

| file | what |
|---|---|
| `summary.md` | headline numbers, funnel, independent checks, CIs, per-type/year/BioProject tables |
| `funnel.png` | main figure: how many samples pass each sequential check |
| `independent_checks.png` | order-independent pass rate for each individual check |
| `completeness.png` | per-field completeness by metagenome type |
| `reusable_estimates.csv` | per-type, unweighted, and `total_in_ncbi`-weighted `reusable` rates with 95% CIs |
| `independent_checks.csv` | counts and shares passing each check independently |
| `by_organism.csv` | completeness, ENVO usage, consistency, and reusable rates by metagenome type |
| `by_year.csv` | per-submission-year completeness and reusable counts |
| `bioproject_summary.csv` | unique BioProjects and top-10 project concentration per metagenome type |
| `bioprojects_top10.csv` | 10 largest BioProjects in the sample and their reusable rates |
| `label_variety.csv` | how many spellings of `env_medium` end up in each category |
| `unmapped_labels.csv` | labels no rule matched, most frequent first |
| `manual_audit_30.csv` | stratified 30-sample sheet for manual rule verification |
| `sequential_recent/` | archived snapshot from sequential newest-first sampling (`-seed 0`) for comparison |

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

## Methods

### Sampling (`uniform_uid`)

- For each of the eight metagenome organism queries (`"<type> metagenome"[Organism]`), the Go harvester paginates through all matching UIDs via NCBI E-utilities `esearch` (`usehistory=y`, `retmax=10000`) and saves the full UID list under `data/uids/`.
- From each organism's full UID list, `2,000` UIDs are drawn uniformly without replacement using a deterministic per-type seed (`seed=42` + organism index, `rand.Perm`), then fetched in batches of `200` via `efetch` HTTP POST. Passing `-seed 0` switches to sequential newest-first harvesting (an earlier sequential snapshot is archived in `results/sequential_recent/`).
- `data/biosamples.jsonl.manifest.json` records the sampling method, seed, `total_in_ncbi`, `uids_fetched`, UID file path, `fetched` count, and timestamps.

### Normalization and MIxS checks

- **Missing-value handling:** case- and whitespace-insensitive matching against the INSDC missing-value vocabulary (`missing`, `not collected`, `not applicable`, `not provided`, `restricted access`, `n/a`, `unknown`, `-`, empty strings) plus common submitter typos (e.g., `not aplicabile`, `unkown`, `not colected`). Applied uniformly across all checks.
- **Habitat mapping & consistency:** ordered, auditable regular-expression rules inspect `env_medium`, `isolation_source`, `env_local_scale`, `host_body_site`, `raw:sample type`, and `env_broad_scale` in priority order, strip ontology IDs, and check whether the mapped category is consistent with the sample's NCBI metagenome organism name. Unmatched labels are logged to `results/unmapped_labels.csv`.
- **MIxS completeness & format:** checks whether all three MIxS `env_*` fields are filled, `collection_date` matches ISO 8601 or legacy INSDC (`DD-Mon-YYYY`), `geo_loc_name` is non-missing, and `lat_lon` matches MIxS decimal-degree `N/S E/W` bounds.
- **Reporting:** computes both a sequential funnel (`funnel.csv`), order-independent per-check pass rates (`independent_checks.csv`), and a breakdown by BioSample `submission_date` year (`by_year.csv`).

### Weighting and uncertainty

- Overall `reusable` is reported both as the **unweighted mean** across the 8 metagenome types and as a **`total_in_ncbi`-weighted estimate** using each type's full count in NCBI from the manifest (`reusable_estimates.csv`).
- **95% confidence intervals** (per type, unweighted overall, and weighted overall) are computed via stratified **BioProject cluster bootstrap** (`1,000` replicates, `seed=42`), resampling BioProject clusters with replacement within each metagenome type. Samples without a BioProject link are treated as singleton clusters of size 1.

## How it works

```
services/biosample-harvester/     Go, standard library only
  internal/eutils      E-utilities client: shared rate limit, retries on 429/5xx,
                       paginated ESearch + HTTP POST EFetch by UIDs
  internal/biosample   streaming XML parser -> flat records with attributes & BioProject
  cmd/harvester        CLI: uniform_uid or sequential sampling, JSONL + UIDs + manifest
analysis/metadata-quality/        Python, pandas + numpy + matplotlib
  normalize.py         missing-value vocabulary, habitat rules, date/lat_lon checks
  analyze.py           per-sample table, funnel, independent checks, weighted CIs, figures
  make_audit.py        stratified 30-sample sheet for manual precision checking
```

The harvester is a rewrite of this repository's earlier PubMed ingestor
(`services/pubmed-ingestor`), reduced from a Kafka pipeline to a single CLI
because this question needs a reproducible file, not a stream.

Rules are deliberately a readable list of regular expressions rather than a
model: the goal is to measure messiness, so the cleaning must be easy to
check and to argue with. `unmapped_labels.csv` shows what the rules miss.

## Limitations

- **Manual rules:** Category boundaries and typo rules are hand-crafted judgement calls (`HABITAT_RULES` / `EXPECTED`); a different rule set shifts intermediate mapping rates. Manual verification of a stratified 30-sample audit sheet (`results/manual_audit_30.csv`) is pending before finalizing the Results section.
- **Unlinked ENA/DDBJ records underestimate cluster variance:** In NCBI BioSample XML, mirrored ENA (`SAME*`) records and some DDBJ/NCBI records omit `<Links target="bioproject">`. Because unlinked samples are treated as singleton clusters in the BioProject bootstrap, the 95% confidence intervals may underestimate true project-level clustering variance.
- **No ontology resolution:** ENVO/UBERON IDs are detected for presence counts, not resolved or validated against ontology hierarchies; records carrying only bare ontology IDs without text labels remain unmapped.
- **Scope (8 metagenome types, weak organism ground truth):** Results cover 8 selected metagenome organism names (`2,000` uniformly sampled UIDs per type) rather than all of BioSample, and checking against the organism name only catches gross contradictions (e.g., soil metagenome labelled feces).
- **Point-in-time snapshot:** Harvested on **2026-12-15** (exact `total_in_ncbi` counts are recorded in `data/biosamples.jsonl.manifest.json`); NCBI BioSample grows and is re-annotated continuously.
- **Format, not ground truth, and BioSample only:** A valid `lat_lon` or ISO date can still be inaccurate, and metadata stored only in SRA runs or BioProject descriptions is not included.
