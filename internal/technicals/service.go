package technicals

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/market/fmp"
	"github.com/davidko/stock-analyzer/internal/market/yahoo"
)

// QuoteSnapshot is cached quote-level fields derived from Yahoo chart meta + last bar.
type QuoteSnapshot struct {
	Currency      string  `json:"currency"`
	Price         float64 `json:"price"`
	ChangePercent float64 `json:"change_percent"`
	Volume        int64   `json:"volume"`
	AsOfUnix      int64   `json:"as_of_unix"`
}

// HistorySnapshot is cached close series for indicators.
type HistorySnapshot struct {
	Closes     []float64 `json:"closes"`
	Timestamps []int64   `json:"timestamps"`
}

// AnalyzeResponse is the MVP JSON payload for /v1/analyze.
type AnalyzeResponse struct {
	Symbol        string    `json:"symbol"`
	Currency      string    `json:"currency"`
	Price         float64   `json:"price"`
	ChangePercent float64   `json:"change_percent"`
	Volume        int64     `json:"volume"`
	SMA10         float64   `json:"sma_10"`
	AsOf          time.Time `json:"as_of"`
	Cached        bool      `json:"cached"`
}

// Service orchestrates cache, Yahoo, FMP, and technical calculations.
type Service struct {
	cfg   config.Config
	cache *cache.Client
	yahoo *yahoo.Client
	fmp   *fmp.Client
}

// NewService builds a technicals service.
func NewService(cfg config.Config, c *cache.Client, y *yahoo.Client, f *fmp.Client) *Service {
	return &Service{cfg: cfg, cache: c, yahoo: y, fmp: f}
}

func quoteKey(symbol string) string {
	return fmt.Sprintf("quote:v1:%s", strings.ToUpper(symbol))
}

func historyKey(symbol, rangeParam, interval string) string {
	return fmt.Sprintf("history:v1:%s:%s:%s", strings.ToUpper(symbol), rangeParam, interval)
}

// Analyze returns price context and SMA for the configured period (default 10).
func (s *Service) Analyze(ctx context.Context, symbol string) (*AnalyzeResponse, error) {
	sym := strings.TrimSpace(strings.ToUpper(symbol))
	if sym == "" {
		sym = strings.ToUpper(config.DefaultTicker())
	}

	qKey := quoteKey(sym)
	hKey := historyKey(sym, s.cfg.YahooChartRange, s.cfg.YahooChartInterval)

	var qSnap QuoteSnapshot
	var hSnap HistorySnapshot
	qHit := s.cache.GetJSON(ctx, qKey, &qSnap) == nil
	hHit := s.cache.GetJSON(ctx, hKey, &hSnap) == nil

	if !qHit || !hHit {
		chart, err := s.yahoo.FetchChart(ctx, sym, s.cfg.YahooChartRange, s.cfg.YahooChartInterval)
		if err != nil {
			return nil, err
		}
		qSnap, hSnap = buildSnapshotsFromChart(chart)
		_ = s.cache.SetJSON(ctx, qKey, qSnap, s.cfg.QuoteCacheTTL)
		_ = s.cache.SetJSON(ctx, hKey, hSnap, s.cfg.HistoryCacheTTL)
	}

	smaVal, ok := SMA(hSnap.Closes, s.cfg.SMAPeriod)
	if !ok {
		return nil, fmt.Errorf("need at least %d daily closes for SMA; got %d", s.cfg.SMAPeriod, len(hSnap.Closes))
	}

	asOf := time.Unix(qSnap.AsOfUnix, 0).UTC()
	if qSnap.AsOfUnix == 0 && len(hSnap.Timestamps) > 0 {
		asOf = time.Unix(hSnap.Timestamps[len(hSnap.Timestamps)-1], 0).UTC()
	}

	return &AnalyzeResponse{
		Symbol:        sym,
		Currency:      qSnap.Currency,
		Price:         qSnap.Price,
		ChangePercent: qSnap.ChangePercent,
		Volume:        qSnap.Volume,
		SMA10:         smaVal,
		AsOf:          asOf,
		Cached:        qHit && hHit,
	}, nil
}

func buildSnapshotsFromChart(chart *yahoo.ChartResponse) (QuoteSnapshot, HistorySnapshot) {
	r := chart.Chart.Result[0]
	meta := r.Meta

	closes := make([]float64, 0, len(r.Timestamp))
	timestamps := make([]int64, 0, len(r.Timestamp))
	if len(r.Indicators.Quote) > 0 {
		qrow := r.Indicators.Quote[0]
		for i := range r.Timestamp {
			c := getClose(qrow.Close, i)
			if c == nil {
				continue
			}
			closes = append(closes, *c)
			timestamps = append(timestamps, r.Timestamp[i])
		}
	}

	price := meta.RegularMarketPrice
	if price == 0 && len(closes) > 0 {
		price = closes[len(closes)-1]
	}

	var vol int64
	if len(r.Indicators.Quote) > 0 {
		qrow := r.Indicators.Quote[0]
		for i := len(r.Timestamp) - 1; i >= 0; i-- {
			v := getVol(qrow.Volume, i)
			if v != nil {
				vol = *v
				break
			}
		}
	}

	changePct := 0.0
	if meta.ChartPreviousClose > 0 && price > 0 {
		changePct = (price - meta.ChartPreviousClose) / meta.ChartPreviousClose * 100
	}

	asOfUnix := int64(0)
	if len(timestamps) > 0 {
		asOfUnix = timestamps[len(timestamps)-1]
	}

	q := QuoteSnapshot{
		Currency:      meta.Currency,
		Price:         price,
		ChangePercent: changePct,
		Volume:        vol,
		AsOfUnix:      asOfUnix,
	}
	h := HistorySnapshot{Closes: closes, Timestamps: timestamps}
	return q, h
}

func getClose(row []*float64, i int) *float64 {
	if i < 0 || i >= len(row) {
		return nil
	}
	return row[i]
}

func getVol(row []*int64, i int) *int64 {
	if i < 0 || i >= len(row) {
		return nil
	}
	return row[i]
}
