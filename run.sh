#!/usr/bin/env bash
# One command on Linux/macOS:  ./run.sh   (extra flags go to the harvester)
# Optional: NCBI_API_KEY=... (3 -> 9 requests/s), NCBI_EMAIL=you@uni.edu
set -euo pipefail
cd "$(dirname "$0")"

go run ./services/biosample-harvester/cmd/harvester -out data/biosamples.jsonl "$@"
python3 -m pip install -q -r analysis/metadata-quality/requirements.txt
python3 analysis/metadata-quality/analyze.py --in data/biosamples.jsonl --out results
