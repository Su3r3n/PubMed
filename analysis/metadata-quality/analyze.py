"""Measure how reusable the environment metadata of metagenome BioSamples is.

Input : data/biosamples.jsonl from the Go harvester.
Output: results/ with per-sample table, metrics, unmapped labels, two figures
        and summary.md with the headline numbers.

    python analysis/metadata-quality/analyze.py [--in data/biosamples.jsonl] [--out results]
"""
from __future__ import annotations

import argparse
import json
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402
import pandas as pd  # noqa: E402

from normalize import (CORE_FIELDS, ENV_TRIAD, EXPECTED, HABITAT_SOURCES,  # noqa: E402
                       date_quality, habitat, is_missing, latlon_quality,
                       normalize_label, uses_envo)

STAGES = [
    ("all", "All samples"),
    ("env_described", "Environment described at all"),
    ("env_mapped", "Environment maps to a category"),
    ("env_consistent", "Category agrees with organism name"),
    ("triad_complete", "All three MIxS env_* fields filled"),
    ("reusable", "+ valid date, place and lat/lon"),
]

INDEPENDENT_CHECKS = [
    ("env_described", "Environment described at all"),
    ("env_mapped", "Environment maps to a category"),
    ("env_consistent", "Category agrees with organism name"),
    ("triad_complete", "All three MIxS env_* fields filled"),
    ("date_valid", "Valid collection_date (ISO or legacy)"),
    ("has_geo_loc_name", "Geographic location filled"),
    ("latlon_valid", "Valid MIxS lat_lon"),
    ("reusable", "All criteria combined (reusable)"),
]


def md_table(df: pd.DataFrame, index: bool = True) -> str:
    """Markdown table without the optional 'tabulate' dependency."""
    d = df.reset_index() if index else df
    head = "| " + " | ".join(map(str, d.columns)) + " |"
    sep = "|" + "---|" * len(d.columns)
    body = ["| " + " | ".join(map(str, r)) + " |" for r in d.itertuples(index=False)]
    return "\n".join([head, sep, *body])


def load(path: Path) -> list[dict]:
    with path.open(encoding="utf-8") as f:
        return [json.loads(line) for line in f if line.strip()]


def per_sample(records: list[dict]) -> pd.DataFrame:
    rows = []
    for r in records:
        a = r.get("attributes") or {}
        cat, field, raw = habitat(a)
        org = r.get("organism") or r.get("query") or ""
        sub_date = str(r.get("submission_date") or "").strip()
        sub_year = sub_date[:4] if len(sub_date) >= 4 and sub_date[:4].isdigit() else "unknown"
        row = {
            "accession": r["accession"],
            "organism": org,
            "bioproject": str(r.get("bioproject") or "").strip(),
            "submission_year": sub_year,
            "package": r.get("package", ""),
            "mims_package": str(r.get("package", "")).startswith(("MIMS", "MIGS", "MIMARKS")),
            "habitat": cat,
            "habitat_field": field,
            "habitat_raw": raw,
            "date_quality": date_quality(a.get("collection_date")),
            "latlon_quality": latlon_quality(a.get("lat_lon")),
        }
        for fld in CORE_FIELDS:
            row[f"has_{fld}"] = not is_missing(a.get(fld))
        for fld in ENV_TRIAD:
            row[f"envo_{fld}"] = uses_envo(a.get(fld))
        row["date_valid"] = row["date_quality"] in ("iso", "legacy")
        row["latlon_valid"] = row["latlon_quality"] == "valid"
        row["env_described"] = any(not is_missing(a.get(s)) for s in HABITAT_SOURCES)
        row["env_mapped"] = cat is not None
        expected = EXPECTED.get(org)
        row["env_consistent"] = row["env_mapped"] and (expected is None or cat in expected)
        row["triad_complete"] = all(row[f"has_{f}"] for f in ENV_TRIAD)
        row["reusable"] = (row["env_consistent"] and row["triad_complete"]
                           and row["date_valid"]
                           and row["has_geo_loc_name"]
                           and row["latlon_valid"])
        rows.append(row)
    return pd.DataFrame(rows)


def funnel(df: pd.DataFrame) -> pd.DataFrame:
    """Each stage keeps only samples that passed every earlier stage."""
    mask = pd.Series(True, index=df.index)
    out = []
    for key, label in STAGES:
        if key != "all":
            mask &= df[key]
        out.append({"stage": label, "n": int(mask.sum()), "share": mask.mean()})
    return pd.DataFrame(out)


def independent_checks(df: pd.DataFrame) -> pd.DataFrame:
    """Share of all samples passing each check independently (order-free)."""
    return pd.DataFrame([
        {"check": label, "n": int(df[key].sum()), "share": df[key].mean()}
        for key, label in INDEPENDENT_CHECKS
    ])


def by_year(df: pd.DataFrame) -> pd.DataFrame:
    """Per-submission-year breakdown without assuming trend comparability."""
    g = df.groupby("submission_year").agg(
        n=("accession", "size"),
        env_mapped=("env_mapped", "mean"),
        env_consistent=("env_consistent", "mean"),
        triad_complete=("triad_complete", "mean"),
        latlon_valid=("latlon_valid", "mean"),
        reusable=("reusable", "mean"),
        reusable_n=("reusable", "sum"),
    )
    g["n"] = g["n"].astype(int)
    g["reusable_n"] = g["reusable_n"].astype(int)
    order = sorted(g.index, key=lambda y: (y == "unknown", y))
    return g.loc[order]


def _bp_group_metrics(sub: pd.DataFrame) -> pd.Series:
    n = len(sub)
    bp = sub["bioproject"][sub["bioproject"] != ""]
    counts = bp.value_counts()
    top10 = int(counts.head(10).sum())
    return pd.Series({
        "n": int(n),
        "with_bioproject": int(len(bp)),
        "unique_bioprojects": int(counts.shape[0]),
        "top10_samples": top10,
        "top10_share": top10 / n if n else 0.0,
    })


def bioproject_stats(df: pd.DataFrame) -> tuple[pd.DataFrame, pd.DataFrame]:
    """Return per-organism BioProject concentration and overall top-10 projects."""
    rows = []
    for org, sub in df.groupby("organism", sort=True):
        s = _bp_group_metrics(sub)
        s.name = org
        rows.append(s)
    all_s = _bp_group_metrics(df)
    all_s.name = "ALL"
    rows.append(all_s)
    by_org = pd.DataFrame(rows)
    for col in ("n", "with_bioproject", "unique_bioprojects", "top10_samples"):
        by_org[col] = by_org[col].astype(int)

    non_empty = df[df["bioproject"] != ""]
    if non_empty.empty:
        top10 = pd.DataFrame(columns=["bioproject", "samples", "share", "reusable"])
    else:
        top10 = (
            non_empty.groupby("bioproject")
            .agg(samples=("accession", "size"), reusable=("reusable", "mean"))
            .sort_values("samples", ascending=False)
            .head(10)
            .assign(share=lambda d: d["samples"] / len(df))
            .reset_index()[["bioproject", "samples", "share", "reusable"]]
        )
    return by_org, top10


def by_organism(df: pd.DataFrame) -> pd.DataFrame:
    cols = {
        "n": ("accession", "size"),
        "mims_package": ("mims_package", "mean"),
        **{f"has_{f}": (f"has_{f}", "mean") for f in CORE_FIELDS},
        **{f"envo_{f}": (f"envo_{f}", "mean") for f in ENV_TRIAD},
        "date_iso": ("date_quality", lambda s: (s == "iso").mean()),
        "latlon_valid": ("latlon_quality", lambda s: (s == "valid").mean()),
        "env_mapped": ("env_mapped", "mean"),
        "env_consistent": ("env_consistent", "mean"),
        "reusable": ("reusable", "mean"),
    }
    g = pd.concat([df.groupby("organism").agg(**cols),
                   df.assign(organism="ALL").groupby("organism").agg(**cols)])
    g["n"] = g["n"].astype(int)
    return g


def label_variety(df: pd.DataFrame, records: list[dict]) -> pd.DataFrame:
    """How many different spellings of env_medium end up in each category."""
    med = pd.DataFrame({
        "raw": [(r.get("attributes") or {}).get("env_medium") for r in records],
        "accession": [r["accession"] for r in records],
    }).merge(df[["accession", "habitat", "habitat_field"]], on="accession")
    med = med[(med["habitat_field"] == "env_medium") & med["habitat"].notna()]
    med["spelling"] = med["raw"].map(normalize_label)
    return (med.groupby("habitat")
               .agg(samples=("accession", "size"),
                    raw_strings=("raw", "nunique"),
                    distinct_spellings=("spelling", "nunique"))
               .sort_values("samples", ascending=False))


def _plot_barh(df: pd.DataFrame, label_col: str, path: Path, title: str,
               highlight_last: bool = False) -> None:
    fig, ax = plt.subplots(figsize=(8, max(3.6, 0.45 * len(df) + 1.1)))
    y = list(range(len(df)))[::-1]
    colors = ["#2468b3"] * len(df)
    if highlight_last and colors:
        colors[-1] = "#1b4370"
    ax.barh(y, df["share"] * 100, color=colors, height=0.62)
    for yi, (_, r) in zip(y, df.iterrows()):
        ax.text(r["share"] * 100 + 1, yi, f"{r['share']:.0%}  (n={r['n']:,})", va="center", fontsize=9)
    ax.set_yticks(y, df[label_col])
    ax.set_xlim(0, 128)
    ax.set_xlabel("Share of samples, %")
    ax.set_title(title, loc="left", fontsize=11)
    ax.spines[["top", "right"]].set_visible(False)
    fig.tight_layout()
    fig.savefig(path, dpi=200)
    plt.close(fig)


def plot_funnel(f: pd.DataFrame, path: Path, title: str) -> None:
    _plot_barh(f, "stage", path, title)


def plot_independent_checks(ind: pd.DataFrame, path: Path, title: str) -> None:
    _plot_barh(ind, "check", path, title, highlight_last=True)


def plot_completeness(org: pd.DataFrame, path: Path) -> None:
    cols = [f"has_{f}" for f in CORE_FIELDS] + ["latlon_valid", "env_consistent", "reusable"]
    labels = [*CORE_FIELDS, "lat_lon valid", "env consistent", "reusable"]
    m = org[cols]
    fig, ax = plt.subplots(figsize=(9, 0.45 * len(m) + 1.6))
    im = ax.imshow(m.values * 100, cmap="Blues", vmin=0, vmax=100, aspect="auto")
    ax.set_xticks(range(len(cols)), labels, rotation=35, ha="right")
    ax.set_yticks(range(len(m)), [f"{i} (n={n:,})" for i, n in zip(m.index, org["n"])])
    for i in range(m.shape[0]):
        for j in range(m.shape[1]):
            v = m.values[i, j] * 100
            ax.text(j, i, f"{v:.0f}", ha="center", va="center", fontsize=8,
                    color="white" if v > 60 else "black")
    fig.colorbar(im, ax=ax, label="% of samples")
    ax.set_title("MIxS field completeness by metagenome type", loc="left", fontsize=11)
    fig.tight_layout()
    fig.savefig(path, dpi=200)
    plt.close(fig)


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--in", dest="inp", default="data/biosamples.jsonl")
    ap.add_argument("--out", default="results")
    args = ap.parse_args()

    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    records = load(Path(args.inp))
    df = per_sample(records)
    f = funnel(df)
    ind = independent_checks(df)
    org = by_organism(df)
    yr = by_year(df)
    bp_org, bp_top10 = bioproject_stats(df)
    variety = label_variety(df, records)
    unmapped = (df[df["habitat"].isna() & df["habitat_raw"].notna()]
                .assign(label=lambda d: d["habitat_raw"].map(normalize_label))
                .groupby(["habitat_field", "label"]).size()
                .sort_values(ascending=False).rename("samples").reset_index())

    df.to_csv(out / "samples.csv", index=False)
    f.to_csv(out / "funnel.csv", index=False)
    ind.to_csv(out / "independent_checks.csv", index=False)
    org.to_csv(out / "by_organism.csv", float_format="%.3f")
    yr.to_csv(out / "by_year.csv", float_format="%.3f")
    bp_org.to_csv(out / "bioproject_summary.csv", float_format="%.3f")
    bp_top10.to_csv(out / "bioprojects_top10.csv", index=False, float_format="%.3f")
    variety.to_csv(out / "label_variety.csv")
    unmapped.to_csv(out / "unmapped_labels.csv", index=False)
    plot_funnel(f, out / "funnel.png", f"How many of {len(df):,} metagenome BioSamples are reusable?")
    plot_independent_checks(ind, out / "independent_checks.png",
                            f"Share of {len(df):,} samples passing each check independently")
    plot_completeness(org, out / "completeness.png")

    raw_medium = sum(1 for r in records if not is_missing((r.get("attributes") or {}).get("env_medium")))
    distinct = len({normalize_label(r["attributes"]["env_medium"]) for r in records
                    if not is_missing((r.get("attributes") or {}).get("env_medium"))})
    lines = [
        "# Summary",
        "",
        f"- Samples analysed: **{len(df):,}** across {df['organism'].nunique()} metagenome types.",
        f"- Samples with `env_medium` filled in: {raw_medium:,} "
        f"({raw_medium / len(df):.0%}), written in **{distinct:,} distinct spellings** "
        f"(after lower-casing and removing ontology IDs).",
        f"- Environment mapped to one of {df['habitat'].nunique()} categories: "
        f"{df['env_mapped'].mean():.0%} of samples.",
        f"- `env_medium` carries an ENVO term ID: {df['envo_env_medium'].mean():.0%}.",
        f"- Valid MIxS `lat_lon`: {(df['latlon_quality'] == 'valid').mean():.0%}; "
        f"ISO 8601 `collection_date`: {(df['date_quality'] == 'iso').mean():.0%}.",
        f"- BioProjects: **{int(bp_org.loc['ALL', 'unique_bioprojects']):,}** unique projects "
        f"(top 10 account for {bp_org.loc['ALL', 'top10_share']:.1%} of samples, "
        f"{int(bp_org.loc['ALL', 'top10_samples']):,}/{len(df):,}).",
        f"- **Reusable by all criteria: {df['reusable'].mean():.0%}** "
        f"({int(df['reusable'].sum()):,} samples).",
        "",
        "## Funnel",
        "",
        md_table(f.assign(share=f["share"].map("{:.1%}".format)), index=False),
        "",
        "## Independent check pass rates",
        "",
        md_table(ind.assign(share=ind["share"].map("{:.1%}".format)), index=False),
        "",
        "## By metagenome type",
        "",
        md_table(org[["n", "env_mapped", "env_consistent", "latlon_valid", "reusable"]]
                 .astype(object).map(lambda v: f"{v:.0%}" if isinstance(v, float) else v)),
        "",
        "## By submission year",
        "",
        md_table(yr[["n", "env_mapped", "triad_complete", "latlon_valid", "reusable", "reusable_n"]]
                 .astype(object).map(lambda v: f"{v:.0%}" if isinstance(v, float) else v)),
        "",
        "## BioProject concentration",
        "",
        md_table(bp_org.assign(top10_share=bp_org["top10_share"].map("{:.1%}".format))),
        "",
        f"Top unmapped labels are in `unmapped_labels.csv` ({len(unmapped):,} distinct).",
    ]
    (out / "summary.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
