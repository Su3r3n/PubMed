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

// Search runs ESearch with usehistory=y so the IDs stay on the server
// and can be fetched page by page with Fetch.
func (c *Client) Search(ctx context.Context, db, term string) (History, error) {
	p := url.Values{}
	p.Set("db", db)
	p.Set("term", term)
	p.Set("usehistory", "y")
	p.Set("retmax", "0")
	p.Set("retmode", "json")

	body, err := c.get(ctx, "esearch.fcgi", p)
	if err != nil {
		return History{}, err
	}
	var r struct {
		ESearchResult struct {
			Count     string `json:"count"`
			WebEnv    string `json:"webenv"`
			QueryKey  string `json:"querykey"`
			ErrorList *struct {
				PhraseNotFound []string `json:"phrasesnotfound"`
			} `json:"errorlist"`
		} `json:"esearchresult"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return History{}, fmt.Errorf("esearch: decode: %w", err)
	}
	n, err := strconv.Atoi(r.ESearchResult.Count)
	if err != nil {
		return History{}, fmt.Errorf("esearch: bad count %q", r.ESearchResult.Count)
	}
	if r.ESearchResult.ErrorList != nil && len(r.ESearchResult.ErrorList.PhraseNotFound) > 0 {
		return History{}, fmt.Errorf("esearch: phrase not found: %v", r.ESearchResult.ErrorList.PhraseNotFound)
	}
	return History{Count: n, WebEnv: r.ESearchResult.WebEnv, QueryKey: r.ESearchResult.QueryKey}, nil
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
	return c.get(ctx, "efetch.fcgi", p)
}

func (c *Client) get(ctx context.Context, endpoint string, p url.Values) ([]byte, error) {
	if c.APIKey != "" {
		p.Set("api_key", c.APIKey)
	}
	if c.Tool != "" {
		p.Set("tool", c.Tool)
	}
	if c.Email != "" {
		p.Set("email", c.Email)
	}
	reqURL := c.BaseURL + "/" + endpoint + "?" + p.Encode()

	var lastErr error
	for attempt := 0; attempt < c.MaxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.tick:
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, err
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
