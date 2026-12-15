"""End-to-end check of analyze.py on a tiny synthetic input (not real data)."""
import json
import sys

import analyze


def _rec(acc, org, sub_date="2024-05-01T00:00:00Z", bp="PRJNA1", **attrs):
    return {"accession": acc, "organism": org, "submission_date": sub_date,
            "bioproject": bp, "package": "MIMS.me.test", "attributes": attrs}


GOOD = dict(collection_date="2019-06-04", geo_loc_name="Japan", lat_lon="35.0 N 139.0 E",
            env_broad_scale="human-associated habitat [ENVO:00009003]",
            env_local_scale="human gut", env_medium="feces [ENVO:00002003]")

RECORDS = [
    _rec("S1", "human gut metagenome", sub_date="2023-01-10", bp="PRJNA1", **GOOD),            # reusable
    _rec("S2", "human gut metagenome", sub_date="2024-02-10", bp="PRJNA1",
         **{**GOOD, "lat_lon": "35.0, 139.0"}),                                  # bad lat_lon
    _rec("S3", "human gut metagenome", sub_date="2024-03-10", bp="PRJNA2", env_medium="Stool"), # mapped, triad incomplete
    _rec("S4", "soil metagenome", sub_date="2024-04-10", bp="PRJNA3",
         **{**GOOD, "env_medium": "feces"}),                                      # inconsistent (has triad!)
    _rec("S5", "soil metagenome", sub_date="2025-05-10", bp="PRJNA3", isolation_source="biofilm"),  # unmapped
    _rec("S6", "soil metagenome", sub_date="", bp="", collection_date="missing"), # nothing described, no bioproject
]


def test_funnel_counts(tmp_path, monkeypatch):
    inp = tmp_path / "in.jsonl"
    inp.write_text("\n".join(json.dumps(r) for r in RECORDS), encoding="utf-8")
    manifest = tmp_path / "in.jsonl.manifest.json"
    manifest.write_text(json.dumps({
        "terms": [
            {"query": '"human gut metagenome"[Organism]', "total_in_ncbi": 900},
            {"query": '"soil metagenome"[Organism]', "total_in_ncbi": 100},
        ]
    }), encoding="utf-8")
    out = tmp_path / "res"
    monkeypatch.setattr(sys, "argv", ["analyze.py", "--in", str(inp), "--out", str(out),
                                      "--bootstraps", "200"])
    analyze.main()

    f = analyze.pd.read_csv(out / "funnel.csv")
    assert f["n"].tolist() == [6, 5, 4, 3, 2, 1]

    ind = analyze.pd.read_csv(out / "independent_checks.csv").set_index("check")
    # S1, S2, S4 all have the env_* triad filled (funnel only kept 2 after consistency).
    assert ind.loc["All three MIxS env_* fields filled", "n"] == 3
    assert ind.loc["All criteria combined (reusable)", "n"] == 1

    yr = analyze.pd.read_csv(out / "by_year.csv", index_col=0)
    assert int(yr.loc["2023", "reusable_n"]) == 1
    assert int(yr.loc["2024", "n"]) == 3
    assert "unknown" in yr.index

    bp_org = analyze.pd.read_csv(out / "bioproject_summary.csv", index_col=0)
    assert int(bp_org.loc["ALL", "unique_bioprojects"]) == 3
    assert int(bp_org.loc["ALL", "with_bioproject"]) == 5
    bp_top = analyze.pd.read_csv(out / "bioprojects_top10.csv")
    assert bp_top.iloc[0]["samples"] == 2

    est = analyze.pd.read_csv(out / "reusable_estimates.csv", index_col=0)
    assert abs(est.loc["ALL (unweighted)", "reusable"] - 1 / 6) < 1e-3
    assert abs(est.loc["ALL (weighted)", "reusable"] - 0.30) < 1e-3
    # soil metagenome has PRJNA3 (2 samples) + singleton S6 = 2 clusters
    assert int(est.loc["soil metagenome", "clusters"]) == 2
    assert ((est["ci95_low"] <= est["reusable"]) & (est["reusable"] <= est["ci95_high"])).all()

    org = analyze.pd.read_csv(out / "by_organism.csv", index_col=0)
    assert org.loc["ALL", "n"] == 6
    assert abs(org.loc["human gut metagenome", "reusable"] - 1 / 3) < 1e-3

    unmapped = analyze.pd.read_csv(out / "unmapped_labels.csv")
    assert unmapped["label"].tolist() == ["biofilm"]

    for name in ["funnel.png", "independent_checks.png", "completeness.png", "summary.md", "samples.csv"]:
        assert (out / name).stat().st_size > 0


def test_placeholders_are_unfilled_everywhere():
    placeholders = [
        "  MISSING  ", "Not Collected", "not applicable", "NOT PROVIDED",
        " NA ", " n/a ", "Unknown", " - ", "   ", "", "not aplicabile", "unkown",
    ]
    recs = [
        _rec(f"P{i}", "soil metagenome",
             collection_date=ph, geo_loc_name=ph, lat_lon=ph,
             env_broad_scale=ph, env_local_scale=ph, env_medium=ph,
             isolation_source=ph)
        for i, ph in enumerate(placeholders)
    ]
    df = analyze.per_sample(recs)
    for col in ["has_collection_date", "has_geo_loc_name", "has_lat_lon",
                "has_env_broad_scale", "has_env_local_scale", "has_env_medium",
                "env_described", "env_mapped", "env_consistent",
                "triad_complete", "date_valid", "latlon_valid", "reusable"]:
        assert not df[col].any(), f"placeholder leaked into {col}"
    assert (df["date_quality"] == "missing").all()
    assert (df["latlon_quality"] == "missing").all()
