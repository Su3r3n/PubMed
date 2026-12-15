"""Build a stratified 30-sample spreadsheet for manual rule verification."""
from __future__ import annotations

import argparse
import json
from pathlib import Path

import pandas as pd

ATTR_COLS = [
    "env_broad_scale",
    "env_local_scale",
    "env_medium",
    "isolation_source",
    "collection_date",
    "geo_loc_name",
    "lat_lon",
]

OUT_COLS = [
    "accession",
    "url",
    "organism",
    "bucket",
    *ATTR_COLS,
    "predicted_habitat",
    "habitat_field",
    "env_consistent",
    "reusable",
    "human_agrees",
    "human_notes",
]


def _pick_spread(pool: pd.DataFrame, n: int, seed: int) -> pd.DataFrame:
    """Pick up to n rows from pool, spreading across organisms before filling."""
    if n <= 0 or pool.empty:
        return pool.iloc[0:0]
    shuffled = pool.sample(frac=1.0, random_state=seed)
    first_pass = shuffled.groupby("organism", sort=True).head(1)
    chosen = first_pass.head(n)
    if len(chosen) < n:
        rest = shuffled.loc[~shuffled.index.isin(chosen.index)].head(n - len(chosen))
        chosen = pd.concat([chosen, rest])
    return chosen


def select_audit_rows(df: pd.DataFrame, seed: int = 42, total: int = 30) -> pd.DataFrame:
    """Select stratified samples across mapped_consistent, unmapped, inconsistent, undescribed."""
    parts: list[pd.DataFrame] = []
    used: set[int] = set()

    def add_bucket(sub: pd.DataFrame, bucket: str) -> None:
        if sub.empty:
            return
        used.update(sub.index.tolist())
        parts.append(sub.assign(bucket=bucket))

    # 2 mapped & consistent per organism (16 total across 8 organisms)
    mc_pool = df[df["env_mapped"] & df["env_consistent"]]
    mc = (
        mc_pool.sample(frac=1.0, random_state=seed)
        .groupby("organism", sort=True)
        .head(2)
    )
    add_bucket(mc, "mapped_consistent")

    # 8 unmapped (environment described, but no rule matched)
    un_pool = df[df["env_described"] & (~df["env_mapped"]) & (~df.index.isin(used))]
    add_bucket(_pick_spread(un_pool, 8, seed + 1), "unmapped")

    # up to 3 inconsistent (mapped category disagrees with organism)
    inc_pool = df[df["env_mapped"] & (~df["env_consistent"]) & (~df.index.isin(used))]
    add_bucket(_pick_spread(inc_pool, 3, seed + 2), "inconsistent")

    # fill remaining slots up to total from undescribed samples
    need = total - sum(len(p) for p in parts)
    if need > 0:
        und_pool = df[(~df["env_described"]) & (~df.index.isin(used))]
        add_bucket(_pick_spread(und_pool, need, seed + 3), "undescribed")

    return pd.concat(parts, ignore_index=True) if parts else df.iloc[0:0]


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--jsonl", default="data/biosamples.jsonl")
    ap.add_argument("--samples", default="results/samples.csv")
    ap.add_argument("--out", default="results/manual_audit_30.csv")
    ap.add_argument("--seed", type=int, default=42)
    args = ap.parse_args()

    df = pd.read_csv(args.samples)
    picked = select_audit_rows(df, seed=args.seed, total=30)

    wanted = set(picked["accession"])
    attrs_by_acc: dict[str, dict] = {}
    with Path(args.jsonl).open(encoding="utf-8") as f:
        for line in f:
            if not line.strip():
                continue
            rec = json.loads(line)
            if rec["accession"] in wanted:
                attrs_by_acc[rec["accession"]] = rec.get("attributes") or {}

    rows = []
    for _, r in picked.iterrows():
        acc = r["accession"]
        attrs = attrs_by_acc.get(acc, {})
        row = {
            "accession": acc,
            "url": f"https://www.ncbi.nlm.nih.gov/biosample/{acc}",
            "organism": r["organism"],
            "bucket": r["bucket"],
            **{c: attrs.get(c, "") for c in ATTR_COLS},
            "predicted_habitat": "" if pd.isna(r["habitat"]) else r["habitat"],
            "habitat_field": "" if pd.isna(r["habitat_field"]) else r["habitat_field"],
            "env_consistent": bool(r["env_consistent"]),
            "reusable": bool(r["reusable"]),
            "human_agrees": "",
            "human_notes": "",
        }
        rows.append(row)

    out_df = pd.DataFrame(rows, columns=OUT_COLS)
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_df.to_csv(out_path, index=False)
    print(f"wrote {len(out_df)} audit rows to {out_path}")
    print(out_df["bucket"].value_counts().to_string())


if __name__ == "__main__":
    main()
