package eutils

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestSearchAndFetchWithRetryOn429(t *testing.T) {
	var fetchCalls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/esearch.fcgi":
			if q.Get("usehistory") != "y" || q.Get("db") != "biosample" {
				t.Errorf("bad esearch params: %v", q)
			}
			w.Write([]byte(`{"esearchresult":{"count":"3","webenv":"WE1","querykey":"1"}}`))
		case "/efetch.fcgi":
			if atomic.AddInt32(&fetchCalls, 1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			if q.Get("WebEnv") != "WE1" || q.Get("retstart") != "0" {
				t.Errorf("bad efetch params: %v", q)
			}
			w.Write([]byte(`<BioSampleSet/>`))
		}
	}))
	defer srv.Close()

	c := NewClient("", "test", "", 1000)
	c.BaseURL = srv.URL

	h, err := c.Search(context.Background(), "biosample", `"soil metagenome"[Organism]`)
	if err != nil {
		t.Fatal(err)
	}
	if h.Count != 3 || h.WebEnv != "WE1" {
		t.Fatalf("history = %+v", h)
	}
	if _, err := c.Fetch(context.Background(), "biosample", h, 0, 3); err != nil {
		t.Fatalf("fetch should succeed after one 429: %v", err)
	}
	if fetchCalls != 2 {
		t.Errorf("want 2 efetch calls, got %d", fetchCalls)
	}
}

func TestPhraseNotFoundIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"esearchresult":{"count":"0","errorlist":{"phrasesnotfound":["\"sooil metagenome\"[Organism]"]}}}`))
	}))
	defer srv.Close()
	c := NewClient("", "test", "", 1000)
	c.BaseURL = srv.URL
	if _, err := c.Search(context.Background(), "biosample", "x"); err == nil {
		t.Fatal("want error for misspelled organism")
	}
}

func TestSearchPageAndFetchIDs(t *testing.T) {
	var fetchCalls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/esearch.fcgi":
			q := r.URL.Query()
			if q.Get("retstart") != "10" || q.Get("retmax") != "2" {
				t.Errorf("bad pagination params: %v", q)
			}
			w.Write([]byte(`{"esearchresult":{"count":"12","webenv":"WE2","querykey":"1","idlist":["101","102"]}}`))
		case "/efetch.fcgi":
			if r.Method != http.MethodPost {
				t.Errorf("want POST, got %s", r.Method)
			}
			if atomic.AddInt32(&fetchCalls, 1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.PostForm.Get("id") != "101,102" {
				t.Errorf("want id=101,102, got %q", r.PostForm.Get("id"))
			}
			w.Write([]byte(`<BioSampleSet/>`))
		}
	}))
	defer srv.Close()

	c := NewClient("", "test", "", 1000)
	c.BaseURL = srv.URL

	res, err := c.SearchPage(context.Background(), "biosample", `"soil metagenome"[Organism]`, 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 12 || len(res.IDs) != 2 || res.IDs[1] != "102" {
		t.Fatalf("unexpected SearchPage result: %+v", res)
	}
	if _, err := c.FetchIDs(context.Background(), "biosample", res.IDs); err != nil {
		t.Fatalf("FetchIDs should succeed after one 429: %v", err)
	}
	if fetchCalls != 2 {
		t.Errorf("want 2 POST efetch calls, got %d", fetchCalls)
	}
}
