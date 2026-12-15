// Package eutils is a small NCBI E-utilities client: ESearch with history
// and EFetch by WebEnv, with one shared rate limit and retries.
// It is the PubMed ingestor's client, reduced to the standard library and
// generalised to any Entrez database.
package eutils

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://eutils.ncbi.nlm.nih.gov/entrez/eutils"

type Client struct {
	BaseURL    string
	APIKey     string
	Tool       string // NCBI asks every client to identify itself
	Email      string
	HTTP       *http.Client
	MaxRetries int

	tick <-chan time.Time
}

// NewClient allows at most rps requests per second across all callers.
// NCBI allows 3 rps without an API key and 10 with one.
func NewClient(apiKey, tool, email string, rps int) *Client {
	if rps <= 0 {
		rps = 3
	}
	return &Client{
		BaseURL:    DefaultBaseURL,
		APIKey:     apiKey,
		Tool:       tool,
		Email:      email,
		HTTP:       newHTTPClient(),
		MaxRetries: 5,
		tick:       time.NewTicker(time.Second / time.Duration(rps)).C,
	}
}

func newHTTPClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if certFile := os.Getenv("SSL_CERT_FILE"); certFile != "" {
		if pem, err := os.ReadFile(certFile); err == nil {
			pool, err := x509.SystemCertPool()
			if err != nil || pool == nil {
				pool = x509.NewCertPool()
			}
			if pool.AppendCertsFromPEM(pem) {
				tr.TLSClientConfig = &tls.Config{RootCAs: pool}
			}
		}
	}
	return &http.Client{Timeout: 60 * time.Second, Transport: tr}
}

// History is the server-side result set that ESearch leaves on NCBI.
type History struct {
	Count    int
	WebEnv   string
	QueryKey string
}

// SearchResult holds one page of ESearch UIDs together with the server history.
type SearchResult struct {
	History
	IDs []string
}

// Search runs ESearch with usehistory=y so the IDs stay on the server
// and can be fetched page by page with Fetch.
func (c *Client) Search(ctx context.Context, db, term string) (History, error) {
	res, err := c.SearchPage(ctx, db, term, 0, 0)
	return res.History, err
}

// SearchPage runs ESearch with usehistory=y and returns up to max UIDs starting at start.
func (c *Client) SearchPage(ctx context.Context, db, term string, start, max int) (SearchResult, error) {
	p := url.Values{}
	p.Set("db", db)
	p.Set("term", term)
	p.Set("usehistory", "y")
	p.Set("retstart", strconv.Itoa(start))
	p.Set("retmax", strconv.Itoa(max))
	p.Set("retmode", "json")

	body, err := c.do(ctx, http.MethodGet, "esearch.fcgi", p)
	if err != nil {
		return SearchResult{}, err
	}
	var r struct {
		ESearchResult struct {
			Count     string   `json:"count"`
			WebEnv    string   `json:"webenv"`
			QueryKey  string   `json:"querykey"`
			IDList    []string `json:"idlist"`
			ErrorList *struct {
				PhraseNotFound []string `json:"phrasesnotfound"`
			} `json:"errorlist"`
		} `json:"esearchresult"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return SearchResult{}, fmt.Errorf("esearch: decode: %w", err)
	}
	n, err := strconv.Atoi(r.ESearchResult.Count)
	if err != nil {
		return SearchResult{}, fmt.Errorf("esearch: bad count %q", r.ESearchResult.Count)
	}
	if r.ESearchResult.ErrorList != nil && len(r.ESearchResult.ErrorList.PhraseNotFound) > 0 {
		return SearchResult{}, fmt.Errorf("esearch: phrase not found: %v", r.ESearchResult.ErrorList.PhraseNotFound)
	}
	return SearchResult{
		History: History{Count: n, WebEnv: r.ESearchResult.WebEnv, QueryKey: r.ESearchResult.QueryKey},
		IDs:     r.ESearchResult.IDList,
	}, nil
}

// Fetch returns one page of full XML records from a search history.
func (c *Client) Fetch(ctx context.Context, db string, h History, start, max int) ([]byte, error) {
	p := url.Values{}
	p.Set("db", db)
	p.Set("WebEnv", h.WebEnv)
	p.Set("query_key", h.QueryKey)
	p.Set("retstart", strconv.Itoa(start))
	p.Set("retmax", strconv.Itoa(max))
	p.Set("retmode", "xml")
	return c.do(ctx, http.MethodGet, "efetch.fcgi", p)
}

// FetchIDs fetches full XML records for an explicit list of UIDs via HTTP POST.
func (c *Client) FetchIDs(ctx context.Context, db string, ids []string) ([]byte, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("efetch: no IDs provided")
	}
	p := url.Values{}
	p.Set("db", db)
	p.Set("id", strings.Join(ids, ","))
	p.Set("retmode", "xml")
	return c.do(ctx, http.MethodPost, "efetch.fcgi", p)
}

func (c *Client) do(ctx context.Context, method, endpoint string, p url.Values) ([]byte, error) {
	if c.APIKey != "" {
		p.Set("api_key", c.APIKey)
	}
	if c.Tool != "" {
		p.Set("tool", c.Tool)
	}
	if c.Email != "" {
		p.Set("email", c.Email)
	}
	encoded := p.Encode()
	reqURL := c.BaseURL + "/" + endpoint
	if method == http.MethodGet {
		reqURL += "?" + encoded
	}

	var lastErr error
	for attempt := 0; attempt < c.MaxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.tick:
		}

		var bodyReader io.Reader
		if method == http.MethodPost {
			bodyReader = strings.NewReader(encoded)
		}
		req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
		if err != nil {
			return nil, err
		}
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		resp, err := c.HTTP.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			switch {
			case readErr != nil:
				lastErr = readErr
			case resp.StatusCode == http.StatusOK:
				return body, nil
			case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
				// NCBI answers 429 when the rate limit is exceeded: worth retrying.
				lastErr = fmt.Errorf("%s: http %d", endpoint, resp.StatusCode)
			default:
				return nil, fmt.Errorf("%s: http %d: %.200s", endpoint, resp.StatusCode, body)
			}
		} else {
			lastErr = err
		}

		backoff := time.Duration(1<<attempt)*time.Second + time.Duration(rand.Intn(500))*time.Millisecond
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(backoff):
		}
	}
	return nil, fmt.Errorf("%s: failed after %d attempts: %w", endpoint, c.MaxRetries, lastErr)
}
