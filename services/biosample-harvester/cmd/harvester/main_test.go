package main

import (
	"reflect"
	"testing"
)

func TestPlanPagesRandomBlocks(t *testing.T) {
	pages := planPages(100000, 2000, 200, 25, 42)
	if len(pages) != 80 {
		t.Fatalf("want 80 blocks of 25, got %d", len(pages))
	}
	gotTotal := 0
	prevEnd := 0
	for i, p := range pages {
		if p.start < prevEnd {
			t.Fatalf("page %d overlaps or is unsorted: prevEnd=%d start=%d", i, prevEnd, p.start)
		}
		if p.start+p.size > 100000 {
			t.Fatalf("page %d out of range: %+v", i, p)
		}
		prevEnd = p.start + p.size
		gotTotal += p.size
	}
	if gotTotal != 2000 {
		t.Fatalf("want 2000 records planned, got %d", gotTotal)
	}
	// Must span far beyond the first 2000 records.
	if pages[len(pages)-1].start < 10000 {
		t.Errorf("expected spread across archive, max start was %d", pages[len(pages)-1].start)
	}
	// Deterministic for same seed, different for another seed.
	again := planPages(100000, 2000, 200, 25, 42)
	if !reflect.DeepEqual(pages, again) {
		t.Fatal("planPages is not deterministic for same seed")
	}
	other := planPages(100000, 2000, 200, 25, 43)
	if reflect.DeepEqual(pages, other) {
		t.Fatal("different seeds produced identical pages")
	}
}

func TestPlanPagesSequential(t *testing.T) {
	p1 := planPages(500, 350, 200, 25, 0)
	want := []page{{0, 200}, {200, 150}}
	if !reflect.DeepEqual(p1, want) {
		t.Fatalf("seed=0: want %+v, got %+v", want, p1)
	}
	p2 := planPages(350, 2000, 200, 25, 42)
	if !reflect.DeepEqual(p2, want) {
		t.Fatalf("limit>=total: want %+v, got %+v", want, p2)
	}
}
