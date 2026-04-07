package screener

// Screener scans a curated universe of tickers using our existing AnalyzeModule1
// (Yahoo chart + FMP /stable/quote — both free-tier).
// It applies "Council of Sages" filter criteria and ranks survivors by composite score.
// Results are stored in Redis under screener:daily:v1.

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/technicals"
)

const (
	redisDailyKey    = "screener:daily:v1"
	screenerCacheTTL = 23 * time.Hour
)

// tickerUniverse is the curated list of stocks screened daily.
// Using Yahoo Finance (free) for chart data + FMP /stable/quote (free) for EPS.
var tickerUniverse = map[string][]string{
	"NYSE": {
		"JPM", "BAC", "WFC", "GS", "MS",     // Financials
		"JNJ", "PFE", "MRK", "ABT", "BMY",   // Healthcare
		"XOM", "CVX", "COP", "SLB", "EOG",   // Energy
		"WMT", "HD", "TGT", "COST", "LOW",   // Consumer
		"GE", "HON", "CAT", "BA", "MMM",     // Industrials
		"KO", "PEP", "MO", "PM", "CL",       // Staples
		"BRK-B", "V", "MA", "AXP", "USB",    // Diversified
	},
	"NASDAQ": {
		"AAPL", "MSFT", "GOOGL", "AMZN", "META", // Big Tech
		"NVDA", "AMD", "INTC", "QCOM", "TXN",    // Semiconductors
		"NFLX", "ADBE", "CRM", "ORCL", "SAP",    // Software
		"TSLA", "CSCO", "PYPL", "EBAY", "AMAT",  // Diversified tech
		"BIIB", "GILD", "AMGN", "REGN", "VRTX",  // Biotech
	},
	"TLV": {
		"NICE", "CHKP", "ICL", "TEVA",          // Large cap
		"FROG", "MNDY", "GLBE", "WIX",          // Tech
		"PRGO", "ZIM",                           // Diversified
	},
}

// AllTickers returns every symbol in the curated universe, flattened across all exchanges.
func AllTickers() []string {
	var out []string
	for _, syms := range tickerUniverse {
		out = append(out, syms...)
	}
	return out
}

// Service runs the global screener.
type Service struct {
	cache   *cache.Client
	techSvc *technicals.Service
	log     *slog.Logger
}

// NewService constructs a screener service.
func NewService(_ string, c *cache.Client, techSvc *technicals.Service, log *slog.Logger) *Service {
	return &Service{cache: c, techSvc: techSvc, log: log}
}

// RunDaily analyses every ticker in the universe, applies filters, ranks, and caches top 5.
func (s *Service) RunDaily(ctx context.Context, exchanges []string, _ int) (*DailyResult, error) {
	filter := DefaultFilter()

	// Collect tickers for requested exchanges.
	var tickers []struct{ sym, exch string }
	for _, exch := range exchanges {
		for _, sym := range tickerUniverse[exch] {
			tickers = append(tickers, struct{ sym, exch string }{sym, exch})
		}
	}
	if len(tickers) == 0 {
		// Fall back to all exchanges if none matched.
		for exch, syms := range tickerUniverse {
			for _, sym := range syms {
				tickers = append(tickers, struct{ sym, exch string }{sym, exch})
			}
		}
	}

	s.log.Info("screener: starting analysis", "tickers", len(tickers))

	// Analyse concurrently with bounded parallelism.
	const concurrency = 5
	sem := make(chan struct{}, concurrency)
	type scanResult struct {
		c  Candidate
		ok bool
	}
	scanResults := make([]scanResult, len(tickers))
	var wg sync.WaitGroup

	for i, t := range tickers {
		i, t := i, t
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			// Small stagger to avoid rate-limiting Yahoo/FMP.
			time.Sleep(time.Duration(i%concurrency) * 120 * time.Millisecond)

			c, ok := s.analyseOne(ctx, t.sym, t.exch, filter)
			scanResults[i] = scanResult{c, ok}
		}()
	}
	wg.Wait()

	var passed []Candidate
	for _, r := range scanResults {
		if r.ok {
			passed = append(passed, r.c)
		}
	}

	sort.Slice(passed, func(i, j int) bool {
		return passed[i].CouncilScore > passed[j].CouncilScore
	})

	topN := 5
	if len(passed) < topN {
		topN = len(passed)
	}

	daily := &DailyResult{
		RunAt:        time.Now().UTC(),
		TopPicks:     passed[:topN],
		TotalScanned: len(tickers),
		TotalPassed:  len(passed),
	}

	if err := s.cache.SetJSON(ctx, redisDailyKey, daily, screenerCacheTTL); err != nil {
		s.log.Error("screener: cache persist failed", "err", err)
	}
	s.log.Info("screener: done", "scanned", daily.TotalScanned, "passed", daily.TotalPassed)
	return daily, nil
}

// GetLatest returns the most recent daily result from Redis (nil if none).
func (s *Service) GetLatest(ctx context.Context) (*DailyResult, error) {
	var result DailyResult
	if err := s.cache.GetJSON(ctx, redisDailyKey, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// analyseOne runs Module1 on a single ticker and checks it against the filter.
func (s *Service) analyseOne(ctx context.Context, sym, exch string, f ScreenerFilter) (Candidate, bool) {
	res, err := s.techSvc.AnalyzeModule1(ctx, sym)
	if err != nil {
		return Candidate{}, false
	}

	price := res.CurrentData.Price
	if price <= 0 {
		return Candidate{}, false
	}

	// P/E ratio — treat 0 as unknown (FMP free tier often omits it).
	var pe float64
	if res.ValueModels.Fundamentals.PERatio != nil {
		pe = *res.ValueModels.Fundamentals.PERatio
	}
	// Reject only when P/E is explicitly available AND exceeds the ceiling.
	if pe > 0 && pe > f.MaxPERatio {
		return Candidate{}, false
	}

	// EPS required for Graham IV.
	var eps float64
	if res.ValueModels.Fundamentals.TrailingEPS != nil && *res.ValueModels.Fundamentals.TrailingEPS > 0 {
		eps = *res.ValueModels.Fundamentals.TrailingEPS
	}

	// Compute Graham IV when EPS is available.
	var iv, mos float64
	if eps > 0 {
		iv = technicals.GrahamIntrinsicValueClassic(eps, 5)
		if iv > 0 {
			if m, ok := technicals.MarginOfSafetyPct(iv, price); ok {
				mos = m
			}
		}
	}

	// Require at least one positive signal: either known P/E is reasonable,
	// or Graham IV shows the stock is undervalued.
	hasPE  := pe > 0 && pe <= f.MaxPERatio
	hasMOS := iv > 0 && mos > 0
	if !hasPE && !hasMOS {
		return Candidate{}, false
	}

	c := Candidate{
		Symbol:          sym,
		Exchange:        exch,
		Price:           price,
		PERatio:         pe,
		EPS:             eps,
		IntrinsicValue:  iv,
		MarginsOfSafety: mos,
	}
	c.CouncilScore = councilScore(c, f)
	return c, true
}

// councilScore computes a composite rank (higher = better).
func councilScore(c Candidate, f ScreenerFilter) float64 {
	var score float64
	// MOS component (max 60 pts): most weight since it combines EPS + price.
	if c.IntrinsicValue > 0 {
		mos := c.MarginsOfSafety
		if mos > 60 {
			mos = 60
		}
		if mos > 0 {
			score += mos
		}
	}
	// P/E component (max 25 pts): lower is better.
	if c.PERatio > 0 && f.MaxPERatio > 0 {
		pe := (1 - c.PERatio/f.MaxPERatio) * 25
		if pe > 0 {
			score += pe
		}
	}
	// Bonus for cheap absolute price relative to IV.
	if c.IntrinsicValue > 0 && c.Price > 0 {
		ratio := c.Price / c.IntrinsicValue
		if ratio < 0.7 {
			score += 15 // deep discount bonus
		}
	}
	return score
}
