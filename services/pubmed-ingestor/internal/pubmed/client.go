package pubmed

import (
	"context"
	"data_ingestion_service/internal/model"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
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

// Search выполняет ESearch и возвращает количество найденных статей
func (c *Client) Search(ctx context.Context, term string) (int, error) {
	endpoint := fmt.Sprintf("%s/esearch.fcgi", c.baseURL)

	params := url.Values{}
	params.Add("db", "pubmed")
	params.Add("term", term)
	params.Add("retmode", "json")
	params.Add("rettype", "count")
	c.addDefaultParams(&params)

	reqURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	body, err := c.doRequestWithRetry(ctx, reqURL)
	if err != nil {
		return 0, err
	}

	var result struct {
		ESearchResult struct {
			Count string `json:"count"`
		} `json:"esearchresult"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, err
	}

	var count int
	fmt.Sscanf(result.ESearchResult.Count, "%d", &count)
	return count, nil
}

// FetchIDs получает пачку PMID статей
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

	body, err := c.doRequestWithRetry(ctx, reqURL)
	if err != nil {
		return nil, err
	}

	var result struct {
		ESearchResult struct {
			IdList []string `json:"idlist"`
		} `json:"esearchresult"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.ESearchResult.IdList, nil
}

// XML-структура ответа EFetch
type PubmedArticleSetXML struct {
	XMLName  xml.Name `xml:"PubmedArticleSet"`
	Articles []struct {
		MedlineCitation struct {
			PMID    string `xml:"PMID"`
			Article struct {
				ArticleTitle string `xml:"ArticleTitle"`
				Journal      struct {
					Title        string `xml:"Title"`
					JournalIssue struct {
						PubDate struct {
							Year        string `xml:"Year"`
							Month       string `xml:"Month"`
							MedlineDate string `xml:"MedlineDate"`
						} `xml:"PubDate"`
					} `xml:"JournalIssue"`
				} `xml:"Journal"`
				Abstract struct {
					AbstractTexts []struct {
						Label string `xml:"Label,attr"`
						Text  string `xml:",chardata"`
					} `xml:"AbstractText"`
				} `xml:"Abstract"`
				AuthorList struct {
					Authors []struct {
						LastName string `xml:"LastName"`
						ForeName string `xml:"ForeName"`
						Initials string `xml:"Initials"`
					} `xml:"Author"`
				} `xml:"AuthorList"`
			} `xml:"Article"`
		} `xml:"MedlineCitation"`
	} `xml:"PubmedArticle"`
}

// FetchSummaries теперь запрашивает EFetch XML с полным текстом абстракта
func (c *Client) FetchSummaries(ctx context.Context, ids []string) ([]model.Article, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	endpoint := fmt.Sprintf("%s/efetch.fcgi", c.baseURL)

	params := url.Values{}
	params.Add("db", "pubmed")
	params.Add("id", strings.Join(ids, ","))
	params.Add("retmode", "xml") // Запрашиваем XML с абстрактами
	c.addDefaultParams(&params)

	reqURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	body, err := c.doRequestWithRetry(ctx, reqURL)
	if err != nil {
		return nil, err
	}

	var xmlData PubmedArticleSetXML
	if err := xml.Unmarshal(body, &xmlData); err != nil {
		return nil, fmt.Errorf("failed to parse pubmed xml: %w", err)
	}

	articles := make([]model.Article, 0, len(xmlData.Articles))
	for _, rawArt := range xmlData.Articles {
		citation := rawArt.MedlineCitation
		art := citation.Article

		// 1. Сбор полного текста абстракта (склеиваем разделы BACKGROUND, METHODS, RESULTS)
		var abstractParts []string
		for _, absText := range art.Abstract.AbstractTexts {
			text := strings.TrimSpace(absText.Text)
			if text == "" {
				continue
			}
			if absText.Label != "" {
				abstractParts = append(abstractParts, fmt.Sprintf("%s: %s", absText.Label, text))
			} else {
				abstractParts = append(abstractParts, text)
			}
		}
		fullAbstract := strings.Join(abstractParts, "\n\n")

		// 2. Сбор авторов
		var authors []string
		for _, author := range art.AuthorList.Authors {
			name := strings.TrimSpace(fmt.Sprintf("%s %s", author.LastName, author.ForeName))
			if name != "" {
				authors = append(authors, name)
			}
		}

		// 3. Дата публикации
		pubDate := art.Journal.JournalIssue.PubDate.MedlineDate
		if pubDate == "" {
			pubDate = strings.TrimSpace(fmt.Sprintf("%s %s", art.Journal.JournalIssue.PubDate.Year, art.Journal.JournalIssue.PubDate.Month))
		}

		articles = append(articles, model.Article{
			PMID:       citation.PMID,
			Title:      strings.TrimSpace(art.ArticleTitle),
			Abstract:   fullAbstract,
			Authors:    authors,
			PubDate:    pubDate,
			Source:     strings.TrimSpace(art.Journal.Title),
			IngestedAt: time.Now().UTC(),
		})
	}

	return articles, nil
}

func (c *Client) doRequestWithRetry(ctx context.Context, reqURL string) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "BioMedRagHub/1.0 (mailto:dev@example.com)")

		resp, err := c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				return io.ReadAll(resp.Body)
			}
			resp.Body.Close()
			lastErr = fmt.Errorf("http error: status %d", resp.StatusCode)

			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return nil, lastErr
			}
		} else {
			lastErr = err
		}

		backoff := time.Duration(math.Pow(2, float64(attempt+1))) * time.Second
		jitter := time.Duration(rand.Intn(500)) * time.Millisecond
		sleepTime := backoff + jitter

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(sleepTime):
		}
	}

	return nil, fmt.Errorf("operation failed after %d retries: %w", c.maxRetries, lastErr)
}
