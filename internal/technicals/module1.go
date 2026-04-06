package technicals

import (
	"fmt"
	"time"

	"github.com/davidko/stock-analyzer/internal/market/fmp"
)

// Module1Response is the JSON envelope for /api/v1/analyze.
type Module1Response struct {
	CurrentData         Module1CurrentData         `json:"current_data"`
	TechnicalIndicators Module1TechnicalIndicators `json:"technical_indicators"`
	ValueModels         Module1ValueModels         `json:"value_models"`
	Cached              bool                       `json:"cached"`
}

// Module1CurrentData mirrors the live quote context.
type Module1CurrentData struct {
	Symbol          string  `json:"symbol"`
	Price           float64 `json:"price"`
	Currency        string  `json:"currency"`
	ChangePercent   float64 `json:"change_percent"`
	Volume          int64   `json:"volume"`
	AsOf            string  `json:"as_of"`
	HistoryBars     int     `json:"history_bars"`
	HistoryRange    string  `json:"history_range"`
	HistoryInterval string  `json:"history_interval"`
}

// Module1TechnicalIndicators groups TA outputs.
type Module1TechnicalIndicators struct {
	SMA10           *float64 `json:"sma_10,omitempty"`
	SMA20           *float64 `json:"sma_20,omitempty"`
	SMA50           *float64 `json:"sma_50,omitempty"`
	PriceVsSMA10Pct *float64 `json:"price_vs_sma_10_pct,omitempty"`
	PriceVsSMA20Pct *float64 `json:"price_vs_sma_20_pct,omitempty"`
	PriceVsSMA50Pct *float64 `json:"price_vs_sma_50_pct,omitempty"`
	RSI14           *float64 `json:"rsi_14,omitempty"`
	RSIRegime       string   `json:"rsi_regime"`
	MACDLine        *float64 `json:"macd_line,omitempty"`
	MACDSignal      *float64 `json:"macd_signal,omitempty"`
	MACDHistogram   *float64 `json:"macd_histogram,omitempty"`
	MACDCrossover   string   `json:"macd_crossover"`
	MACDAboveSignal bool     `json:"macd_above_signal"`
}

// Module1ValueModels holds fundamentals + Graham intrinsic value.
type Module1ValueModels struct {
	Fundamentals Module1Fundamentals `json:"fundamentals"`
	Graham       Module1Graham       `json:"graham"`
}

// Module1Fundamentals from FMP /stable/quote (free tier where available).
type Module1Fundamentals struct {
	TrailingEPS *float64 `json:"trailing_eps,omitempty"`
	PERatio     *float64 `json:"pe_ratio,omitempty"`
}

// Module1Graham documents the classic EPS × (8.5 + 2g) estimate; g is fixed at 5% here.
type Module1Graham struct {
	IntrinsicValue    *float64 `json:"intrinsic_value,omitempty"`
	MarginOfSafetyPct *float64 `json:"margin_of_safety_pct,omitempty"`
	EPSUsed           *float64 `json:"eps_used,omitempty"`
	EPSSource         string   `json:"eps_source,omitempty"`
	GrowthRatePct     float64  `json:"growth_rate_pct_assumed"`
	GrowthSource      string   `json:"growth_source,omitempty"`
	Formula           string   `json:"formula"`
	DataQualityNote   string   `json:"data_quality_note,omitempty"`
}

// ParsedFundamentals is cached in Redis and reused for Graham logic.
type ParsedFundamentals struct {
	TrailingEPS *float64 `json:"trailing_eps,omitempty"`
	PERatio     *float64 `json:"pe_ratio,omitempty"`
}

// ParseQuoteFundamentals maps FMP v3 quote into ParsedFundamentals (EPS + P/E only).
func ParseQuoteFundamentals(q *fmp.QuoteItem) ParsedFundamentals {
	var p ParsedFundamentals
	if q == nil {
		return p
	}
	if q.Eps > 0 {
		p.TrailingEPS = ptrF(q.Eps)
	} else if q.ForwardEps > 0 {
		p.TrailingEPS = ptrF(q.ForwardEps)
	}
	if q.Pe > 0 {
		p.PERatio = ptrF(q.Pe)
	}
	return p
}

func ptrF(v float64) *float64 { return &v }

func pctVsMA(price, ma float64) *float64 {
	if ma == 0 {
		return nil
	}
	x := (price - ma) / ma * 100
	return &x
}

func buildModule1Response(
	symbol string,
	qSnap QuoteSnapshot,
	hSnap HistorySnapshot,
	closes []float64,
	fund ParsedFundamentals,
	grahamEPSNote string,
	historyRange, historyInterval string,
	cached bool,
) (*Module1Response, error) {
	if len(closes) == 0 {
		return nil, fmt.Errorf("empty close series")
	}
	price := qSnap.Price
	if price == 0 {
		price = closes[len(closes)-1]
	}

	asOf := time.Unix(qSnap.AsOfUnix, 0).UTC()
	if qSnap.AsOfUnix == 0 && len(hSnap.Timestamps) > 0 {
		asOf = time.Unix(hSnap.Timestamps[len(hSnap.Timestamps)-1], 0).UTC()
	}

	cur := Module1CurrentData{
		Symbol:          symbol,
		Price:           price,
		Currency:        qSnap.Currency,
		ChangePercent:   qSnap.ChangePercent,
		Volume:          qSnap.Volume,
		AsOf:            asOf.Format(time.RFC3339),
		HistoryBars:     len(closes),
		HistoryRange:    historyRange,
		HistoryInterval: historyInterval,
	}

	ti := Module1TechnicalIndicators{
		RSIRegime:     "unavailable",
		MACDCrossover: "unavailable",
	}

	if v, ok := SMA(closes, 10); ok {
		ti.SMA10 = ptrF(v)
		ti.PriceVsSMA10Pct = pctVsMA(price, v)
	}
	if v, ok := SMA(closes, 20); ok {
		ti.SMA20 = ptrF(v)
		ti.PriceVsSMA20Pct = pctVsMA(price, v)
	}
	if v, ok := SMA(closes, 50); ok {
		ti.SMA50 = ptrF(v)
		ti.PriceVsSMA50Pct = pctVsMA(price, v)
	}

	if rsi, ok := RSI(closes, 14); ok {
		ti.RSI14 = ptrF(rsi)
		ti.RSIRegime = RSIRegime(rsi, true)
	}

	if m, ok := MACD(closes); ok {
		ti.MACDLine = ptrF(m.Line)
		ti.MACDSignal = ptrF(m.Signal)
		ti.MACDHistogram = ptrF(m.Histogram)
		ti.MACDCrossover = m.Crossover
		ti.MACDAboveSignal = m.MACDAboveSignal
	}

	vf := Module1Fundamentals{
		TrailingEPS: fund.TrailingEPS,
		PERatio:     fund.PERatio,
	}

	gr := Module1Graham{
		Formula:       "intrinsic_value = eps × (8.5 + 2 × g), g = expected annual growth (percent points)",
		GrowthRatePct: defaultGrahamGrowthPct,
		GrowthSource:  "fixed_5pct",
	}

	growthPct := defaultGrahamGrowthPct

	if fund.TrailingEPS != nil && *fund.TrailingEPS > 0 {
		eps := fund.TrailingEPS
		iv := GrahamIntrinsicValueClassic(*eps, growthPct)
		if iv > 0 {
			gr.IntrinsicValue = ptrF(iv)
			gr.EPSUsed = eps
			gr.EPSSource = "fmp_stable_quote_eps"
			if mos, ok := MarginOfSafetyPct(iv, price); ok {
				gr.MarginOfSafetyPct = ptrF(mos)
			}
		}
	} else if grahamEPSNote != "" {
		gr.DataQualityNote = grahamEPSNote
	} else {
		gr.DataQualityNote =
			"Graham IV not computed: no usable EPS in fundamentals (cached quote may omit EPS for this symbol—wait for cache TTL or clear Redis module1:fund:v7:*)."
	}

	return &Module1Response{
		CurrentData:         cur,
		TechnicalIndicators: ti,
		ValueModels: Module1ValueModels{
			Fundamentals: vf,
			Graham:       gr,
		},
		Cached: cached,
	}, nil
}
