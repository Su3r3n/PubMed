package biosample

import (
	"os"
	"strings"
	"testing"
)

func TestParseFixture(t *testing.T) {
	f, err := os.Open("testdata/efetch_sample.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var got []Record
	n, err := Parse(f, func(r Record) error { got = append(got, r); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || len(got) != 2 {
		t.Fatalf("want 2 records, got n=%d len=%d", n, len(got))
	}

	a := got[0]
	if a.Accession != "SAMN17654321" || a.TaxID != "408170" || a.Organism != "human gut metagenome" {
		t.Errorf("header fields: %+v", a)
	}
	if a.Package != "MIMS.me.human-gut.6.0" {
		t.Errorf("package = %q", a.Package)
	}
	if a.BioProject != "PRJNA123456" {
		t.Errorf("bioproject = %q", a.BioProject)
	}
	if a.Attributes["env_medium"] != "feces [ENVO:00002003]" {
		t.Errorf("env_medium = %q", a.Attributes["env_medium"])
	}
	if a.RawNames["isolation_source"] != "Isolation source" {
		t.Errorf("raw name of isolation_source = %q", a.RawNames["isolation_source"])
	}

	b := got[1]
	if b.Attributes["collection_date"] != "missing" {
		t.Errorf("null value must be kept as typed, got %q", b.Attributes["collection_date"])
	}
	if b.Attributes["raw:sample type"] != "rhizosphere soil" {
		t.Errorf("unharmonized attribute lost: %v", b.Attributes)
	}
}

func TestParseReportsNCBIError(t *testing.T) {
	_, err := Parse(strings.NewReader(`<eFetchResult><ERROR>Empty result</ERROR></eFetchResult>`), func(Record) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "Empty result") {
		t.Fatalf("want NCBI error surfaced, got %v", err)
	}
}

func TestDuplicateAttributesAreJoined(t *testing.T) {
	xml := `<BioSampleSet><BioSample accession="X"><Attributes>
<Attribute attribute_name="host" harmonized_name="host">Homo sapiens</Attribute>
<Attribute attribute_name="Host" harmonized_name="host">human</Attribute>
</Attributes></BioSample></BioSampleSet>`
	var r Record
	if _, err := Parse(strings.NewReader(xml), func(x Record) error { r = x; return nil }); err != nil {
		t.Fatal(err)
	}
	if r.Attributes["host"] != "Homo sapiens | human" {
		t.Errorf("host = %q", r.Attributes["host"])
	}
}
