package domain

import "time"

// Symbol is a normalized exchange ticker (e.g. FROG, AAPL).
type Symbol string

// Money is a decimal amount in a specific currency (use shopspring/decimal later if needed).
type Money struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

// OHLCV is one bar of market data.
type OHLCV struct {
	Time   time.Time `json:"time"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume int64     `json:"volume"`
}

// TimeRange describes a window for historical queries.
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// TechnicalSpec describes a requested indicator computation (extensible).
type TechnicalSpec struct {
	Symbol Symbol `json:"symbol"`
	// PeriodDays is used for simple moving averages, RSI windows, etc.
	PeriodDays int `json:"period_days"`
}

// BasicAnalysis is a minimal cross-pillar snapshot for early APIs.
type BasicAnalysis struct {
	Symbol    Symbol    `json:"symbol"`
	AsOf      time.Time `json:"as_of"`
	Currency  string    `json:"currency"`
	LastPrice float64   `json:"last_price"`
	SMA10     float64   `json:"sma_10"`
}
