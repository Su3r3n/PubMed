// Package biosample turns NCBI BioSample XML into flat records.
package biosample

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Record is one BioSample with every attribute kept, so that the analysis
// step decides what counts as "filled in", not the harvester.
type Record struct {
	Accession      string            `json:"accession"`
	SubmissionDate string            `json:"submission_date,omitempty"`
	TaxID          string            `json:"taxid,omitempty"`
	Organism       string            `json:"organism,omitempty"`
	BioProject     string            `json:"bioproject,omitempty"`
	Package        string            `json:"package,omitempty"`
	Attributes     map[string]string `json:"attributes"`
	// RawNames maps each harmonized name back to the name the submitter typed.
	RawNames map[string]string `json:"raw_names,omitempty"`
	Query    string            `json:"query,omitempty"`
}

type xmlSample struct {
	Accession      string `xml:"accession,attr"`
	SubmissionDate string `xml:"submission_date,attr"`
	Description    struct {
		Organism struct {
			TaxID string `xml:"taxonomy_id,attr"`
			Name  string `xml:"taxonomy_name,attr"`
		} `xml:"Organism"`
	} `xml:"Description"`
	Package    string `xml:"Package"`
	Attributes []struct {
		Name       string `xml:"attribute_name,attr"`
		Harmonized string `xml:"harmonized_name,attr"`
		Value      string `xml:",chardata"`
	} `xml:"Attributes>Attribute"`
	Links []struct {
		Target string `xml:"target,attr"`
		Label  string `xml:"label,attr"`
		Value  string `xml:",chardata"`
	} `xml:"Links>Link"`
}

// Parse streams <BioSample> elements out of an EFetch response and calls
// emit for each one. It does not load the whole page into structs at once.
func Parse(r io.Reader, emit func(Record) error) (int, error) {
	dec := xml.NewDecoder(r)
	n := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, fmt.Errorf("biosample xml: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if se.Name.Local == "ERROR" {
			var msg string
			_ = dec.DecodeElement(&msg, &se)
			return n, fmt.Errorf("efetch error: %s", strings.TrimSpace(msg))
		}
		if se.Name.Local != "BioSample" {
			continue
		}
		var s xmlSample
		if err := dec.DecodeElement(&s, &se); err != nil {
			return n, fmt.Errorf("biosample xml: %w", err)
		}
		if err := emit(toRecord(s)); err != nil {
			return n, err
		}
		n++
	}
}

func toRecord(s xmlSample) Record {
	bp := ""
	for _, l := range s.Links {
		if strings.EqualFold(l.Target, "bioproject") {
			bp = strings.TrimSpace(l.Label)
			if bp == "" {
				bp = strings.TrimSpace(l.Value)
			}
			break
		}
	}
	rec := Record{
		Accession:      s.Accession,
		SubmissionDate: s.SubmissionDate,
		TaxID:          s.Description.Organism.TaxID,
		Organism:       s.Description.Organism.Name,
		BioProject:     bp,
		Package:        strings.TrimSpace(s.Package),
		Attributes:     make(map[string]string, len(s.Attributes)),
		RawNames:       make(map[string]string),
	}
	for _, a := range s.Attributes {
		// harmonized_name is NCBI's mapping of the submitter's field name to
		// the standard one; it is missing for fields NCBI could not map.
		key := a.Harmonized
		if key == "" {
			key = "raw:" + strings.ToLower(strings.TrimSpace(a.Name))
		} else if a.Name != a.Harmonized {
			rec.RawNames[key] = a.Name
		}
		val := strings.TrimSpace(a.Value)
		if _, dup := rec.Attributes[key]; dup {
			rec.Attributes[key] += " | " + val
			continue
		}
		rec.Attributes[key] = val
	}
	if len(rec.RawNames) == 0 {
		rec.RawNames = nil
	}
	return rec
}
