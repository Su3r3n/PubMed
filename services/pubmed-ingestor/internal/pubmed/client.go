package pubmed

import (
	"context"
	"data_ingestion_service/internal/model"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	limiter    *rate.Limiter
	maxRetries int
}

func NewClient(baseURL, apiKey string, rps int, timeout time.Duration, maxRetries int) *Client {
	return &Client{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: timeout},
		limiter:    rate.NewLimiter(rate.Limit(rps), 1),
		maxRetries: maxRetries,
	}
}

func (c *Client) addDefaultParams(params *url.Values) {
	params.Add("tool", "biomed_rag_hub")
	params.Add("email", "dev@example.com")
	if c.apiKey != "" {
		params.Add("api_key", c.apiKey)
	}
}

// Search выполняет ESearch и возвращает общее количество результатов
func (c *Client) Search(ctx context.Context, term string) (int, error) {
	endpoint := fmt.Sprintf("%s/esearch.fcgi", c.baseURL)

	params := url.Values{}
	params.Add("db", "pubmed")
	params.Add("term", term)
	params.Add("retmode", "json")
	params.Add("rettype", "count")
	c.addDefaultParams(&params)

	reqURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	var result struct {
		ESearchResult struct {
			Count string `json:"count"`
		} `json:"esearchresult"`
	}

	err := c.doWithRetry(ctx, reqURL, &result)
	if err != nil {
		return 0, err
	}

	var count int
	fmt.Sscanf(result.ESearchResult.Count, "%d", &count)
	return count, nil
}

// FetchIDs возвращает список PMID
func (c *Client) FetchIDs(ctx context.Context, job model.FetchJob) ([]string, error) {
	endpoint := fmt.Sprintf("%s/esearch.fcgi", c.baseURL)

	params := url.Values{}
	params.Add("db", "pubmed")
	params.Add("term", job.Term)
	params.Add("retstart", fmt.Sprintf("%d", job.RetStart))
	params.Add("retmax", fmt.Sprintf("%d", job.RetMax))
	params.Add("retmode", "json")
	c.addDefaultParams(&params)

	reqURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	var result struct {
		ESearchResult struct {
			IdList []string `json:"idlist"`
		} `json:"esearchresult"`
	}

	if err := c.doWithRetry(ctx, reqURL, &result); err != nil {
		return nil, err
	}

	return result.ESearchResult.IdList, nil
}

// FetchSummaries забирает метаданные статей
func (c *Client) FetchSummaries(ctx context.Context, ids []string) ([]model.Article, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	endpoint := fmt.Sprintf("%s/esummary.fcgi", c.baseURL)

	params := url.Values{}
	params.Add("db", "pubmed")
	params.Add("id", strings.Join(ids, ","))
	params.Add("retmode", "json")
	c.addDefaultParams(&params)

	reqURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	var rawResp struct {
		Result map[string]json.RawMessage `json:"result"`
	}

	if err := c.doWithRetry(ctx, reqURL, &rawResp); err != nil {
		return nil, err
	}

	articles := make([]model.Article, 0, len(ids))
	for _, id := range ids {
		msg, exists := rawResp.Result[id]
		if !exists {
			continue
		}

		var summary struct {
			Title   string `json:"title"`
			PubDate string `json:"pubdate"`
			Source  string `json:"source"`
			Authors []struct {
				Name string `json:"name"`
			} `json:"authors"`
		}

		if err := json.Unmarshal(msg, &summary); err == nil {
			var authorNames []string
			for _, a := range summary.Authors {
				authorNames = append(authorNames, a.Name)
			}

			articles = append(articles, model.Article{
				PMID:       id,
				Title:      summary.Title,
				Authors:    authorNames,
				PubDate:    summary.PubDate,
				Source:     summary.Source,
				IngestedAt: time.Now().UTC(),
			})
		}
	}

	return articles, nil
}

func (c *Client) doWithRetry(ctx context.Context, reqURL string, target any) error {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "BioMedRagHub/1.0 (mailto:dev@example.com)")

		resp, err := c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				return json.NewDecoder(resp.Body).Decode(target)
			}
			resp.Body.Close()
			lastErr = fmt.Errorf("http error: status %d", resp.StatusCode)

			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return lastErr
			}
		} else {
			lastErr = err
		}

		// При 429 делаем паузу с Backoff: 2s, 4s, 8s...
		backoff := time.Duration(math.Pow(2, float64(attempt+1))) * time.Second
		jitter := time.Duration(rand.Intn(500)) * time.Millisecond
		sleepTime := backoff + jitter

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleepTime):
		}
	}

	return fmt.Errorf("operation failed after %d retries: %w", c.maxRetries, lastErr)
}
