package domain

import "context"

// NewsPulseProvider aggregates headlines and sentiment for a symbol.
type NewsPulseProvider interface {
	LatestPulse(ctx context.Context, symbol Symbol) (any, error)
}

// KeyMetricsProvider returns price, change %, and volume.
type KeyMetricsProvider interface {
	KeyMetrics(ctx context.Context, symbol Symbol) (any, error)
}

// IndexWeightsProvider predicts index rebalance supply/demand effects.
type IndexWeightsProvider interface {
	RebalanceOutlook(ctx context.Context, symbol Symbol) (any, error)
}

// DualListingFXProvider analyzes currency gaps for dual-listed names.
type DualListingFXProvider interface {
	DualListingGap(ctx context.Context, symbol Symbol) (any, error)
}

// TechnicalIndicatorEngine computes indicators (MA, RSI, MACD, etc.).
type TechnicalIndicatorEngine interface {
	Compute(ctx context.Context, spec TechnicalSpec) (any, error)
	Basic(ctx context.Context, symbol Symbol) (*BasicAnalysis, error)
}

// VolatilityVolumeProvider covers scans, book depth, abnormal volume, ex-div.
type VolatilityVolumeProvider interface {
	VolatilitySnapshot(ctx context.Context, symbol Symbol) (any, error)
}

// MacroRatesProvider covers central bank and FX context.
type MacroRatesProvider interface {
	MacroSnapshot(ctx context.Context, symbol Symbol) (any, error)
}

// FundamentalsProvider is peer matrix and quality/metrics data.
type FundamentalsProvider interface {
	Fundamentals(ctx context.Context, symbol Symbol) (any, error)
}

// ZacksRankProvider is live rank / ESP / scores (adapters may scrape — comply with ToS).
type ZacksRankProvider interface {
	ZacksRank(ctx context.Context, symbol Symbol) (any, error)
}

// ZacksListsProvider checks membership in curated Zacks lists.
type ZacksListsProvider interface {
	ListMembership(ctx context.Context, symbol Symbol) (any, error)
}

// AnalystTargetsProvider aggregates bank/targets and recommendations.
type AnalystTargetsProvider interface {
	AnalystTargets(ctx context.Context, symbol Symbol) (any, error)
}

// ValuationAggregator combines targets and models into upside / fair value.
type ValuationAggregator interface {
	WeightedUpside(ctx context.Context, symbol Symbol) (any, error)
}

// CreditRatingProvider integrates local ratings (e.g. Maalot, Midroog).
type CreditRatingProvider interface {
	LocalCredit(ctx context.Context, symbol Symbol) (any, error)
}

// ScannerProvider integrates external screeners (TradingView, Finviz, etc.).
type ScannerProvider interface {
	ScannerHits(ctx context.Context, symbol Symbol) (any, error)
}

// EarningsIntelProvider covers insider, institutional, whisper, report history.
type EarningsIntelProvider interface {
	EarningsIntel(ctx context.Context, symbol Symbol) (any, error)
}

// RiskAlertsProvider emits geopolitical, regulatory, FX exposure signals.
type RiskAlertsProvider interface {
	RiskAlerts(ctx context.Context, symbol Symbol) (any, error)
}

// ValueModelsEngine runs Buffett / Graham style models.
type ValueModelsEngine interface {
	ValueModels(ctx context.Context, symbol Symbol) (any, error)
}

// MomentumValueScreener finds momentum + cheap valuation combinations.
type MomentumValueScreener interface {
	MomentumValue(ctx context.Context, symbol Symbol) (any, error)
}

// AlertEvaluator runs a real-time loop over portfolios (implementations notify).
type AlertEvaluator interface {
	EvaluatePortfolio(ctx context.Context, portfolioID string) (any, error)
}
