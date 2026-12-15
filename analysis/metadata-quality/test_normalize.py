"""Run with:  python -m pytest analysis/metadata-quality"""
import math

from normalize import (date_quality, habitat, is_missing, latlon_quality,
                       normalize_label, uses_envo)


def test_missing_values():
    placeholders = [
        None, "", "   ", float("nan"), math.nan,
        "missing", "MISSING", "  Missing  ", "Missing: control sample",
        "not collected", "  NOT COLLECTED  ", "not  collected", "not_collected",
        "not applicable", "Not Applicable", "not_applicable",
        "not provided", "  not  provided ", "not_provided",
        "NA", "na", " NA ", "N/A", "n/a", "  n / a  ",
        "unknown", "UNKNOWN", " Unknown ", "unkown",
        "not aplicabile", "not aplicable", "not colected", "mising", "not availabel",
        "-", " - ", "–", "...", "?",
    ]
    for v in placeholders:
        assert is_missing(v), repr(v)
        assert not uses_envo(v), repr(v)
        assert date_quality(v) == "missing", repr(v)
        assert latlon_quality(v) == "missing", repr(v)
        assert habitat({"env_medium": v, "isolation_source": v}) == (None, None, None), repr(v)
    for v in ["Nagano", "nasal swab", "2019", "feces", "Mississippi"]:
        assert not is_missing(v), v


def test_habitat_priority_and_rules():
    assert habitat({"env_medium": "feces [ENVO:00002003]"})[0] == "feces"
    assert habitat({"env_medium": "Stool"})[0] == "feces"
    assert habitat({"env_medium": "marine sediment"})[0] == "sediment"
    assert habitat({"env_medium": "activated sludge"})[0] == "wastewater"
    assert habitat({"env_medium": "wastewater"})[0] == "wastewater"
    assert habitat({"env_medium": "rhizosphere soil"})[0] == "soil"
    assert habitat({"isolation_source": "oropharyngeal swab"})[0] == "oral"
    assert habitat({"isolation_source": "oropharynx"})[0] == "oral"
    assert habitat({"isolation_source": "soft palate"})[0] == "oral"
    assert habitat({"isolation_source": "the hard palate"})[0] == "oral"
    assert habitat({"isolation_source": "opposite cheek"})[0] == "oral"
    assert habitat({"isolation_source": "soil12"})[0] == "soil"
    assert habitat({"isolation_source": "technosols"})[0] == "soil"
    assert habitat({"isolation_source": "from farmland cultivation"})[0] == "soil"
    assert habitat({"isolation_source": "epilimnion"})[0] == "freshwater"
    assert habitat({"isolation_source": "hot spring"})[0] == "freshwater"
    assert habitat({"isolation_source": "spring 2020"})[0] is None
    assert habitat({"isolation_source": "wastwater"})[0] == "wastewater"
    assert habitat({"isolation_source": "tougue-coating"})[0] == "oral"
    assert habitat({"isolation_source": "oralcavity"})[0] == "oral"
    assert habitat({"env_medium": "sulphate-reducing sediement"})[0] == "sediment"
    assert habitat({"isolation_source": "subtropical reservoirs"})[0] == "freshwater"
    assert habitat({"isolation_source": "environment"})[0] is None
    assert habitat({"env_medium": "organic material"})[0] is None
    # env_medium is missing, falls back to isolation_source
    cat, field, _ = habitat({"env_medium": "missing", "isolation_source": "saliva"})
    assert (cat, field) == ("oral", "isolation_source")
    # filled but unmapped text is reported for rule improvement
    cat, field, raw = habitat({"env_medium": "biofilm"})
    assert cat is None and field == "env_medium" and raw == "biofilm"
    assert habitat({})[0] is None


def test_envo():
    assert uses_envo("feces [ENVO:00002003]")
    assert not uses_envo("feces")
    assert not uses_envo("missing")


def test_dates():
    assert date_quality("2019-06-04") == "iso"
    assert date_quality("2019") == "iso"
    assert date_quality("2019-01/2019-03") == "iso"
    assert date_quality("10-Mar-2019") == "legacy"
    assert date_quality("summer 2019") == "invalid"
    assert date_quality("not collected") == "missing"


def test_lat_lon():
    assert latlon_quality("34.98 N 138.38 E") == "valid"
    assert latlon_quality("34.98 N 138.38E") == "valid"
    assert latlon_quality("34.98, 138.38") == "invalid"
    assert latlon_quality("95 N 10 E") == "invalid"
    assert latlon_quality("missing") == "missing"


def test_label_normalisation():
    assert normalize_label("Feces [ENVO:00002003]") == normalize_label("feces")
    assert normalize_label("human_gut") == "human gut"
    assert normalize_label("ENVO:02000140") == "envo:02000140"
    assert normalize_label("[ENVO:000004287]") == "envo:000004287"
