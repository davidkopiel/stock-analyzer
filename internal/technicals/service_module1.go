package technicals

import (
	"context"
	"fmt"
	"strings"

	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/market/fmp"
)

// module1ChartBundle is cached together so price meta and OHLC stay aligned.
type module1ChartBundle struct {
	Quote   QuoteSnapshot   `json:"quote"`
	History HistorySnapshot `json:"history"`
}

func module1ChartKey(symbol, rangeParam, interval string) string {
	return fmt.Sprintf("module1:chart:%s:%s:%s", strings.ToUpper(symbol), rangeParam, interval)
}

func module1FundKey(symbol string) string {
	return fmt.Sprintf("module1:fund:v7:%s", strings.ToUpper(symbol))
}

func truncateMsg(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

func fundHasPositiveEPS(f ParsedFundamentals) bool {
	return f.TrailingEPS != nil && *f.TrailingEPS > 0
}

// grahamEPSNote explains why Graham IV was skipped (empty when EPS is usable).
func grahamEPSNote(hasFMPKey bool, fetchErr error, fund ParsedFundamentals, fundamentalsFromCache bool, sym string) string {
	if fundHasPositiveEPS(fund) {
		return ""
	}
	if !hasFMPKey {
		return "FMP_API_KEY is not set in this API process (for Docker Compose, put it in project-root .env and ensure the api service loads that file). Without a key, no FMP quote is fetched."
	}
	if fetchErr != nil {
		return "FMP /stable/quote request failed: " + truncateMsg(fetchErr.Error(), 320) +
			" Fix the key, plan limits, or symbol; see API logs if needed."
	}
	if fundamentalsFromCache {
		return fmt.Sprintf(
			"Cached fundamentals for %s contain no usable EPS. FMP often omits `eps` on Basic/free for some symbols. Clear Redis key module1:fund:v7:%s or wait for HISTORY_CACHE_TTL, then retry.",
			sym, sym,
		)
	}
	return "FMP /stable/quote returned, but trailing/forward EPS is missing or ≤ 0 for this symbol. The payload may omit EPS for your plan or ticker, or TTM EPS is not positive. Graham IV needs a positive EPS."
}

// AnalyzeModule1 loads Yahoo chart history, FMP v3 quote (EPS for Graham), and technicals.
func (s *Service) AnalyzeModule1(ctx context.Context, symbol string) (*Module1Response, error) {
	sym := strings.TrimSpace(strings.ToUpper(symbol))
	if sym == "" {
		sym = strings.ToUpper(config.DefaultTicker())
	}

	rng := s.cfg.YahooAnalyzeRange
	iv := s.cfg.YahooAnalyzeInterval
	cKey := module1ChartKey(sym, rng, iv)
	fKey := module1FundKey(sym)

	var bundle module1ChartBundle
	var fund ParsedFundamentals

	cHit := s.cache.GetJSON(ctx, cKey, &bundle) == nil
	hasKey := s.cfg.FMPAPIKey != ""
	var fHit bool
	if hasKey {
		fHit = s.cache.GetJSON(ctx, fKey, &fund) == nil
	} else {
		fund = ParsedFundamentals{}
	}

	if !cHit {
		chart, err := s.yahoo.FetchChart(ctx, sym, rng, iv)
		if err != nil {
			return nil, err
		}
		q, h := buildSnapshotsFromChart(chart)
		bundle = module1ChartBundle{Quote: q, History: h}
		_ = s.cache.SetJSON(ctx, cKey, bundle, s.cfg.HistoryCacheTTL)
	}

	var fetchErr error
	if hasKey && !fHit {
		var q *fmp.QuoteItem
		q, fetchErr = s.fmp.FetchQuote(ctx, sym)
		fund = ParseQuoteFundamentals(q)
		if q != nil {
			_ = s.cache.SetJSON(ctx, fKey, fund, s.cfg.HistoryCacheTTL)
		}
	}

	note := grahamEPSNote(hasKey, fetchErr, fund, fHit, sym)

	closes := append([]float64(nil), bundle.History.Closes...)
	out, err := buildModule1Response(sym, bundle.Quote, bundle.History, closes, fund, note, rng, iv, cHit && fHit)
	if err != nil {
		return nil, err
	}
	return out, nil
}
