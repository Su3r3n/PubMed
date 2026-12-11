# One command on Windows:  powershell -ExecutionPolicy Bypass -File run.ps1
# Optional: $env:NCBI_API_KEY="..." (3 -> 9 requests/s), $env:NCBI_EMAIL="you@uni.edu"
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

go run ./services/biosample-harvester/cmd/harvester -out data/biosamples.jsonl @args
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

python -m pip install -q -r analysis/metadata-quality/requirements.txt
python analysis/metadata-quality/analyze.py --in data/biosamples.jsonl --out results
