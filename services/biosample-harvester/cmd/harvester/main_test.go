package main

import (
	"reflect"
	"strconv"
	"testing"
)

func TestSampleIDsUniform(t *testing.T) {
	uids := make([]string, 1000)
	for i := range uids {
		uids[i] = strconv.Itoa(i + 1)
	}
	got := sampleIDs(uids, 100, 42)
	if len(got) != 100 {
		t.Fatalf("want 100 UIDs, got %d", len(got))
	}
	seen := map[string]bool{}
	prev := 0
	for _, id := range got {
		if seen[id] {
			t.Fatalf("duplicate UID %s", id)
		}
		seen[id] = true
		n, _ := strconv.Atoi(id)
		if n <= prev {
			t.Fatalf("expected ascending original order, got %d after %d", n, prev)
		}
		prev = n
	}
	if prev < 500 {
		t.Errorf("expected spread across all 1000 UIDs, max index was %d", prev)
	}
	if !reflect.DeepEqual(got, sampleIDs(uids, 100, 42)) {
		t.Fatal("sampleIDs is not deterministic for same seed")
	}
	if reflect.DeepEqual(got, sampleIDs(uids, 100, 43)) {
		t.Fatal("different seeds produced identical samples")
	}
}

func TestSampleIDsSequential(t *testing.T) {
	uids := []string{"10", "20", "30", "40"}
	if got := sampleIDs(uids, 2, 0); !reflect.DeepEqual(got, []string{"10", "20"}) {
		t.Fatalf("seed=0: got %v", got)
	}
	if got := sampleIDs(uids, 10, 42); !reflect.DeepEqual(got, uids) {
		t.Fatalf("limit>=len: got %v", got)
	}
}
