# Summary

- Samples analysed: **16,000** across 8 metagenome types.
- Samples with `env_medium` filled in: 6,554 (41%), written in **65 distinct spellings** (after lower-casing and removing ontology IDs).
- Environment mapped to one of 11 categories: 79% of samples.
- `env_medium` carries an ENVO term ID: 22%.
- Valid MIxS `lat_lon`: 58%; ISO 8601 `collection_date`: 94%.
- **Reusable by all criteria: 22%** (3,587 samples).

## Funnel

| stage | n | share |
|---|---|---|
| All samples | 16000 | 100.0% |
| Environment described at all | 13547 | 84.7% |
| Environment maps to a category | 12570 | 78.6% |
| Category agrees with organism name | 12490 | 78.1% |
| All three MIxS env_* fields filled | 4654 | 29.1% |
| + valid date, place and lat/lon | 3587 | 22.4% |

## By metagenome type

| organism | n | env_mapped | env_consistent | latlon_valid | reusable |
|---|---|---|---|---|---|
| freshwater metagenome | 2000 | 82% | 82% | 68% | 29% |
| human gut metagenome | 2000 | 52% | 52% | 22% | 16% |
| human oral metagenome | 2000 | 95% | 95% | 64% | 34% |
| marine metagenome | 2000 | 97% | 97% | 57% | 17% |
| mouse gut metagenome | 2000 | 79% | 79% | 61% | 17% |
| sediment metagenome | 2000 | 73% | 69% | 83% | 39% |
| soil metagenome | 2000 | 56% | 56% | 94% | 26% |
| wastewater metagenome | 2000 | 95% | 95% | 18% | 1% |
| ALL | 16000 | 79% | 78% | 58% | 22% |

Top unmapped labels are in `unmapped_labels.csv` (51 distinct).
