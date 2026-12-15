# Summary

- Samples analysed: **16,000** across 8 metagenome types.
- Samples with `env_medium` filled in: 6,414 (40%), written in **831 distinct spellings** (after lower-casing and removing ontology IDs).
- Environment mapped to one of 17 categories: 73% of samples.
- `env_medium` carries an ENVO term ID: 8%.
- Valid MIxS `lat_lon`: 51%; ISO 8601 `collection_date`: 84%.
- BioProjects: **5,517** unique projects (top 10 account for 5.6% of samples, 892/16,000).
- **Reusable by all criteria: 17%** (2,738 samples).

## Funnel

| stage | n | share |
|---|---|---|
| All samples | 16000 | 100.0% |
| Environment described at all | 13314 | 83.2% |
| Environment maps to a category | 11623 | 72.6% |
| Category agrees with organism name | 11300 | 70.6% |
| All three MIxS env_* fields filled | 4692 | 29.3% |
| + valid date, place and lat/lon | 2738 | 17.1% |

## Independent check pass rates

| check | n | share |
|---|---|---|
| Environment described at all | 13314 | 83.2% |
| Environment maps to a category | 11623 | 72.6% |
| Category agrees with organism name | 11300 | 70.6% |
| All three MIxS env_* fields filled | 5212 | 32.6% |
| Valid collection_date (ISO or legacy) | 13485 | 84.3% |
| Geographic location filled | 13886 | 86.8% |
| Valid MIxS lat_lon | 8153 | 51.0% |
| All criteria combined (reusable) | 2738 | 17.1% |

## By metagenome type

| organism | n | env_mapped | env_consistent | latlon_valid | reusable |
|---|---|---|---|---|---|
| freshwater metagenome | 2000 | 77% | 75% | 77% | 30% |
| human gut metagenome | 2000 | 65% | 64% | 39% | 13% |
| human oral metagenome | 2000 | 73% | 72% | 50% | 18% |
| marine metagenome | 2000 | 69% | 68% | 45% | 17% |
| mouse gut metagenome | 2000 | 68% | 68% | 45% | 14% |
| sediment metagenome | 2000 | 73% | 65% | 70% | 20% |
| soil metagenome | 2000 | 72% | 71% | 66% | 18% |
| wastewater metagenome | 2000 | 85% | 83% | 14% | 6% |
| ALL | 16000 | 73% | 71% | 51% | 17% |

## By submission year

| submission_year | n | env_mapped | triad_complete | latlon_valid | reusable | reusable_n |
|---|---|---|---|---|---|---|
| 2008 | 1 | 0% | 0% | 0% | 0% | 0 |
| 2009 | 4 | 0% | 0% | 0% | 0% | 0 |
| 2010 | 4 | 0% | 0% | 0% | 0% | 0 |
| 2011 | 14 | 57% | 0% | 0% | 0% | 0 |
| 2012 | 26 | 31% | 23% | 23% | 15% | 4 |
| 2013 | 52 | 60% | 54% | 25% | 19% | 10 |
| 2014 | 135 | 58% | 39% | 33% | 14% | 19 |
| 2015 | 228 | 85% | 59% | 51% | 25% | 57 |
| 2016 | 368 | 76% | 61% | 47% | 23% | 86 |
| 2017 | 699 | 81% | 47% | 51% | 16% | 112 |
| 2018 | 598 | 77% | 41% | 63% | 24% | 143 |
| 2019 | 1082 | 54% | 23% | 47% | 13% | 139 |
| 2020 | 1003 | 75% | 36% | 66% | 20% | 202 |
| 2021 | 1279 | 72% | 37% | 63% | 24% | 307 |
| 2022 | 1506 | 71% | 32% | 58% | 20% | 304 |
| 2023 | 2355 | 73% | 38% | 43% | 11% | 269 |
| 2024 | 2213 | 72% | 21% | 53% | 14% | 304 |
| 2025 | 2158 | 75% | 28% | 50% | 17% | 362 |
| 2026 | 2275 | 76% | 29% | 43% | 18% | 420 |

## BioProject concentration

| index | n | with_bioproject | unique_bioprojects | top10_samples | top10_share |
|---|---|---|---|---|---|
| freshwater metagenome | 2000 | 1588 | 752 | 162 | 8.1% |
| human gut metagenome | 2000 | 1030 | 667 | 136 | 6.8% |
| human oral metagenome | 2000 | 1140 | 434 | 204 | 10.2% |
| marine metagenome | 2000 | 867 | 477 | 122 | 6.1% |
| mouse gut metagenome | 2000 | 1280 | 886 | 113 | 5.7% |
| sediment metagenome | 2000 | 1459 | 781 | 153 | 7.6% |
| soil metagenome | 2000 | 1488 | 1269 | 53 | 2.6% |
| wastewater metagenome | 2000 | 1573 | 297 | 841 | 42.0% |
| ALL | 16000 | 10425 | 5517 | 892 | 5.6% |

Top unmapped labels are in `unmapped_labels.csv` (872 distinct).
