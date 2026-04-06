package screener

import "time"

// Candidate is a stock that passed the initial screener filter.
type Candidate struct {
	Symbol            string  `json:"symbol"`
	Name              string  `json:"name"`
	Exchange          string  `json:"exchange"`
	Price             float64 `json:"price"`
	MarketCap         float64 `json:"market_cap"`
	PERatio           float64 `json:"pe_ratio"`
	OperatingMarginPct float64 `json:"operating_margin_pct"`
	RevenueGrowthPct  float64 `json:"revenue_growth_pct"`
	// Graham fields (populated after the scoring pass).
	EPS            float64 `json:"eps"`
	IntrinsicValue float64 `json:"intrinsic_value"`
	MarginsOfSafety float64 `json:"margin_of_safety_pct"`
	// CouncilScore is the composite "Council of Sages" rank (higher = better).
	CouncilScore float64 `json:"council_score"`
}

// DailyResult is stored in Redis and served to the frontend.
type DailyResult struct {
	RunAt      time.Time   `json:"run_at"`
	TopPicks   []Candidate `json:"top_picks"`
	TotalScanned int       `json:"total_scanned"`
	TotalPassed  int       `json:"total_passed"`
}

// ScreenerFilter holds the criteria applied by the screener.
type ScreenerFilter struct {
	MaxPERatio            float64 // default 20 (acts as a rough proxy for "below industry average")
	MinOperatingMarginPct float64 // default 15
	MinRevenueGrowthPct   float64 // default 0 (positive growth)
	MinMarketCapUSD       float64 // default 200_000_000 (200 M)
}

// DefaultFilter returns the standard "Council of Sages" filter.
func DefaultFilter() ScreenerFilter {
	return ScreenerFilter{
		MaxPERatio:            20,
		MinOperatingMarginPct: 15,
		MinRevenueGrowthPct:   0,
		MinMarketCapUSD:       200_000_000,
	}
}
