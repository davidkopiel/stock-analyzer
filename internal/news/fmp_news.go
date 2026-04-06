package news

// FMPNews fetches the latest stock news from the FMP /stable/news/stock endpoint.
// This covers US and global markets with associated ticker symbols.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const fmpNewsURL = "https://financialmodelingprep.com/stable/news/stock"

type fmpNewsItem struct {
	Symbol        string `json:"symbol"`
	PublishedDate string `json:"publishedDate"`
	Title         string `json:"title"`
	Text          string `json:"text"`
	URL           string `json:"url"`
	Site          string `json:"site"`
}

// FetchFMPNews fetches the latest news articles from FMP for the given symbols.
// If symbols is empty, it fetches general market news.
func FetchFMPNews(ctx context.Context, client *http.Client, apiKey string, symbols []string, limit int) ([]Item, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("fmp news: API key not set")
	}
	if limit <= 0 {
		limit = 50
	}

	v := url.Values{}
	v.Set("limit", fmt.Sprintf("%d", limit))
	if len(symbols) > 0 {
		v.Set("tickers", strings.Join(symbols, ","))
	}
	reqURL := fmpNewsURL + "?" + v.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fmp news: fetch failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("fmp news: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fmp news: status %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	var rows []fmpNewsItem
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("fmp news: parse json: %w", err)
	}

	now := time.Now().UTC()
	var items []Item
	for _, raw := range rows {
		headline := strings.TrimSpace(raw.Title)
		if headline == "" {
			continue
		}
		pub := parseFMPNewsDate(raw.PublishedDate)
		sentiment, kws := ClassifySentiment(headline, raw.Text)
		id := ArticleID("fmp", raw.URL, headline)
		items = append(items, Item{
			ID:          id,
			Source:      "fmp",
			Symbol:      strings.ToUpper(strings.TrimSpace(raw.Symbol)),
			Headline:    headline,
			Summary:     truncate(strings.TrimSpace(raw.Text), 300),
			URL:         raw.URL,
			PublishedAt: pub,
			FetchedAt:   now,
			Sentiment:   sentiment,
			Keywords:    kws,
		})
	}
	return items, nil
}

func parseFMPNewsDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
