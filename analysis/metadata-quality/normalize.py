"""Rules that turn free-text BioSample metadata into comparable values.

Everything here is a deliberate, readable dictionary rather than a model:
the point of the project is to measure how messy the metadata is, so the
cleaning step must be easy to audit and argue with.
"""
from __future__ import annotations

import math
import re

# MIxS core fields every metagenome sample is expected to carry.
ENV_TRIAD = ["env_broad_scale", "env_local_scale", "env_medium"]
CORE_FIELDS = ["collection_date", "geo_loc_name", "lat_lon", *ENV_TRIAD]

# Fields consulted, in order, to decide what the sampled material was.
# env_medium is the MIxS field for exactly this; the others are fallbacks
# that submitters use instead of it.
HABITAT_SOURCES = ["env_medium", "isolation_source", "env_local_scale",
                   "host_body_site", "raw:sample type", "env_broad_scale"]

# INSDC "missing value" vocabulary plus the variants and common typos seen in practice.
_NULL_RE = re.compile(
    r"^\s*(mi(?:ss|s)ing|not[\s_]+a(?:pp|p)licab(?:le|ile|el)|"
    r"not[\s_]+co(?:ll|l)ect(?:ed|d)|not[\s_]+provid(?:ed|e)|"
    r"restricted[\s_]+access|n\s*/\s*a|na|none|null|unknown|unkown|"
    r"unspecified|not[\s_]+availab(?:le|el|ile)|not[\s_]+determined)\b"
    r"|^\s*[-–—.?]+\s*$",
    re.I,
)


def is_missing(value: object) -> bool:
    if value is None:
        return True
    if isinstance(value, float) and math.isnan(value):
        return True
    s = str(value).strip()
    return s == "" or bool(_NULL_RE.match(s))


# (category, pattern). Order matters: the first match wins, so specific
# materials come before the habitats that contain them
# ("marine sediment" is sediment, "wastewater" is not freshwater).
HABITAT_RULES: list[tuple[str, re.Pattern]] = [(c, re.compile(p, re.I)) for c, p in [
    ("feces",        r"\b(feces|faeces|fecal|faecal|stool|excrement|dung|manure)\b"),
    ("gut content",  r"\b(gut|intestin\w*|colon\w*|c(a)?ecum|caecal|cecal|ileum|ileal|jejun\w*|rumen|digesta|gastrointestinal)\b"),
    ("oral",         r"\b(saliva|oral|oralcavity|mouth|dental|plaque|tongue|tougue|(sub|supra)?gingiv\w*|tooth|teeth|oropharyn\w*|palate|cheek|buccal)\b"),
    ("skin",         r"\b(skin|epiderm\w*|sebum)\b"),
    ("respiratory",  r"\b(sputum|nasal|nasopharyn\w*|lung|bronch\w*|airway|throat)\b"),
    ("urogenital",   r"\b(vagin\w*|urine|urethr\w*|cervi\w*)\b"),
    ("blood",        r"\b(blood|plasma|serum)\b"),
    ("wastewater",   r"\b(waste ?water|wastwater|sewage|sludge|influent|effluent|bioreactor|anaerobic digest\w*)\b"),
    ("sediment",     r"\b(sediment\w*|sediement\w*|mud|silt)\b"),
    ("soil",         r"\b(soil(?:s|\d+)?|rhizospher\w*|rhizoplane|bulk soil|topsoil|subsoil|technosol\w*|farmland|cropland|peat)\b"),
    ("seawater",     r"\b(sea ?water|marine water|ocean\w*|marine|coastal water|estuar\w*|brine)\b"),
    ("freshwater",   r"\b(fresh ?water|lake|river|pond|stream|groundwater|reservoirs?|(?:hot |thermal )spring\w*|spring water|epilimnion|hypolimnion|drinking water|tap water)\b"),
    ("plant",        r"\b(leaf|leaves|phyllospher\w*|root|stem|seed|plant)\b"),
    ("air or dust",  r"\b(air|aerosol|dust)\b"),
    ("food",         r"\b(food|milk|cheese|ferment\w*|kimchi|meat)\b"),
    ("host tissue",  r"\b(tissue|biopsy|mucosa)\b"),
    ("water (unspecified)", r"\bwater\b"),
]]

# Which categories are consistent with each NCBI metagenome organism name.
EXPECTED = {
    "human gut metagenome": {"feces", "gut content", "host tissue"},
    "mouse gut metagenome": {"feces", "gut content", "host tissue"},
    "human oral metagenome": {"oral", "host tissue"},
    "soil metagenome": {"soil", "plant", "sediment"},
    "marine metagenome": {"seawater", "sediment", "water (unspecified)"},
    "freshwater metagenome": {"freshwater", "sediment", "water (unspecified)"},
    "wastewater metagenome": {"wastewater", "water (unspecified)"},
    "sediment metagenome": {"sediment"},
}

_ONTOLOGY_ID = re.compile(r"\b(ENVO|UBERON|PO|FOODON|NCIT)[:_]\d{5,}", re.I)
_ENVO_ID = re.compile(r"\bENVO[:_]\d{5,}", re.I)


def habitat(attrs: dict) -> tuple[str | None, str | None, str | None]:
    """Return (category, source field, raw text) for a sample's attributes.

    The category comes from the first source field that is filled in and
    matches a rule; if a filled field matches nothing, the raw text is still
    returned so the unmapped labels can be listed and the rules improved.
    """
    first_unmapped = (None, None)
    for field in HABITAT_SOURCES:
        val = attrs.get(field)
        if is_missing(val):
            continue
        text = _ONTOLOGY_ID.sub(" ", str(val))
        for cat, rx in HABITAT_RULES:
            if rx.search(text):
                return cat, field, str(val)
        if first_unmapped[0] is None:
            first_unmapped = (field, str(val))
    return None, first_unmapped[0], first_unmapped[1]


def uses_envo(value: object) -> bool:
    return not is_missing(value) and bool(_ENVO_ID.search(str(value)))


# INSDC accepts ISO 8601 (with ranges) and a few legacy forms like 10-Mar-2019.
_ISO_DATE = re.compile(r"^\d{4}(-\d{2}(-\d{2})?)?(T[\d:.Z+-]+)?(/\d{4}(-\d{2}(-\d{2})?)?)?$")
_LEGACY_DATE = re.compile(r"^(\d{1,2}-)?[A-Za-z]{3}-\d{4}$")


def date_quality(value: object) -> str:
    """'iso', 'legacy' (valid INSDC, not ISO), 'invalid' or 'missing'."""
    if is_missing(value):
        return "missing"
    s = str(value).strip()
    if _ISO_DATE.match(s):
        return "iso"
    if _LEGACY_DATE.match(s):
        return "legacy"
    return "invalid"


_LAT_LON = re.compile(r"^\s*(\d{1,2}(\.\d+)?)\s*([NS])\s+(\d{1,3}(\.\d+)?)\s*([EW])\s*$", re.I)


def latlon_quality(value: object) -> str:
    """'valid' (MIxS 'd.dd N d.dd E' within range), 'invalid' or 'missing'."""
    if is_missing(value):
        return "missing"
    m = _LAT_LON.match(str(value))
    if not m:
        return "invalid"
    lat, lon = float(m.group(1)), float(m.group(4))
    return "valid" if lat <= 90 and lon <= 180 else "invalid"


def normalize_label(value: object) -> str:
    """Collapse case, spacing and ontology IDs so that 'Feces [ENVO:00002003]'
    and 'feces' count as one spelling when counting distinct labels."""
    s = _ONTOLOGY_ID.sub("", str(value)).lower()
    s = re.sub(r"[\[\]()_]", " ", s)
    cleaned = re.sub(r"\s+", " ", s).strip()
    if not cleaned:
        return re.sub(r"[\[\]()]", "", str(value)).lower().strip()
    return cleaned
