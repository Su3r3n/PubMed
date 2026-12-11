"""End-to-end check of analyze.py on a tiny synthetic input (not real data)."""
import json
import sys

import analyze


def _rec(acc, org, **attrs):
    return {"accession": acc, "organism": org, "package": "MIMS.me.test", "attributes": attrs}


GOOD = dict(collection_date="2019-06-04", geo_loc_name="Japan", lat_lon="35.0 N 139.0 E",
            env_broad_scale="human-associated habitat [ENVO:00009003]",
            env_local_scale="human gut", env_medium="feces [ENVO:00002003]")

RECORDS = [
    _rec("S1", "human gut metagenome", **GOOD),                                  # reusable
    _rec("S2", "human gut metagenome", **{**GOOD, "lat_lon": "35.0, 139.0"}),    # bad lat_lon
    _rec("S3", "human gut metagenome", env_medium="Stool"),                     # mapped, triad incomplete
    _rec("S4", "soil metagenome", **{**GOOD, "env_medium": "feces"}),           # inconsistent
    _rec("S5", "soil metagenome", isolation_source="biofilm"),                  # unmapped
    _rec("S6", "soil metagenome", collection_date="missing"),                   # nothing described
]


def test_funnel_counts(tmp_path, monkeypatch):
    inp = tmp_path / "in.jsonl"
    inp.write_text("\n".join(json.dumps(r) for r in RECORDS), encoding="utf-8")
    out = tmp_path / "res"
    monkeypatch.setattr(sys, "argv", ["analyze.py", "--in", str(inp), "--out", str(out)])
    analyze.main()

    f = analyze.pd.read_csv(out / "funnel.csv")
    assert f["n"].tolist() == [6, 5, 4, 3, 2, 1]

    org = analyze.pd.read_csv(out / "by_organism.csv", index_col=0)
    assert org.loc["ALL", "n"] == 6
    assert abs(org.loc["human gut metagenome", "reusable"] - 1 / 3) < 1e-3

    unmapped = analyze.pd.read_csv(out / "unmapped_labels.csv")
    assert unmapped["label"].tolist() == ["biofilm"]

    for name in ["funnel.png", "completeness.png", "summary.md", "samples.csv"]:
        assert (out / name).stat().st_size > 0
