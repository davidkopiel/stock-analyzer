package yahoo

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

const chartBaseURL = "https://query1.finance.yahoo.com/v8/finance/chart"

// Client fetches Yahoo Finance chart data (no crumb/session required for v8 chart).
type Client struct {
	httpClient *http.Client
	userAgent  string
}

// NewClient returns a Yahoo chart HTTP client.
func NewClient(userAgent string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  userAgent,
	}
}

// FetchChart retrieves daily (or other) bars for symbol.
func (c *Client) FetchChart(ctx context.Context, symbol, rangeParam, interval string) (*ChartResponse, error) {
	sym := strings.TrimSpace(strings.ToUpper(symbol))
	if sym == "" {
		return nil, fmt.Errorf("empty symbol")
	}
	u, err := url.Parse(chartBaseURL + "/" + url.PathEscape(sym))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("range", rangeParam)
	q.Set("interval", interval)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo chart: status %d: %s", res.StatusCode, truncate(string(body), 200))
	}

	var out ChartResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("yahoo chart json: %w", err)
	}
	if out.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo chart error: %s — %s", out.Chart.Error.Code, out.Chart.Error.Description)
	}
	if len(out.Chart.Result) == 0 {
		return nil, fmt.Errorf("yahoo chart: empty result")
	}
	return &out, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
