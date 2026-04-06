package fmp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const stableBase = "https://financialmodelingprep.com/stable"

// Client calls Financial Modeling Prep REST endpoints (free-tier friendly).
type Client struct {
	httpClient *http.Client
	apiKey     string
}

// NewClient builds an FMP client. apiKey may be empty (calls will error until configured).
func NewClient(apiKey string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 25 * time.Second},
		apiKey:     strings.TrimSpace(apiKey),
	}
}

// APIKey returns the configured key (may be empty).
func (c *Client) APIKey() string { return c.apiKey }

func (c *Client) get(ctx context.Context, requestURL string) ([]byte, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("fmp: FMP_API_KEY is not set")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apikey", c.apiKey)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	bodyStr := string(body)
	if looksLikeFMPAPIError(bodyStr) {
		return nil, fmt.Errorf("fmp: %s", truncate(bodyStr, 280))
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fmp: status %d: %s", res.StatusCode, truncate(bodyStr, 200))
	}
	return body, nil
}

func looksLikeFMPAPIError(body string) bool {
	lower := strings.ToLower(body)
	return strings.Contains(lower, `"error message"`) ||
		strings.Contains(lower, "invalid api") ||
		strings.Contains(lower, "limit reached") ||
		strings.Contains(lower, "premium endpoint")
}

// FetchQuote returns the first quote row from GET /stable/quote?symbol=... (apikey in header).
// Legacy api/v3/quote/{symbol} is discontinued for new FMP accounts (after Aug 2025).
func (c *Client) FetchQuote(ctx context.Context, symbol string) (*QuoteItem, error) {
	sym := strings.ToUpper(strings.TrimSpace(symbol))
	if sym == "" {
		return nil, fmt.Errorf("fmp: empty symbol")
	}
	v := url.Values{}
	v.Set("symbol", sym)
	u := stableBase + "/quote?" + v.Encode()
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	rows, err := ParseQuoteResponse(body)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("fmp: quote empty for %s", sym)
	}
	return &rows[0], nil
}

// SymbolSearchHit is one row from GET /stable/search-symbol.
type SymbolSearchHit struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
}

// SearchSymbol calls GET /stable/search-symbol?query=... (apikey in header).
func (c *Client) SearchSymbol(ctx context.Context, query string) ([]SymbolSearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("fmp: empty search query")
	}
	v := url.Values{}
	v.Set("query", q)
	u := stableBase + "/search-symbol?" + v.Encode()
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	return ParseSearchSymbolResponse(body)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
