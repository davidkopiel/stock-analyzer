package technicals

// MACDResult holds the standard MACD line, signal, and histogram on the last bar,
// plus a crossover label comparing the last two histograms.
type MACDResult struct {
	Line       float64
	Signal     float64
	Histogram  float64
	Crossover  string
	MACDAboveSignal bool
}

// MACD computes MACD(12,26,9) on closing prices (oldest first).
func MACD(closes []float64) (MACDResult, bool) {
	const fast, slow, sig = 12, 26, 9
	// Need enough MACD bars after the slow EMA warms up for a 9-period signal EMA.
	if len(closes) < 50 {
		return MACDResult{}, false
	}
	ema12 := EMA(closes, fast)
	ema26 := EMA(closes, slow)
	if ema12 == nil || ema26 == nil {
		return MACDResult{}, false
	}
	start := slow - 1
	macdLen := len(closes) - start
	macdSlice := make([]float64, macdLen)
	for i := 0; i < macdLen; i++ {
		idx := start + i
		macdSlice[i] = ema12[idx] - ema26[idx]
	}
	sigSeries := EMA(macdSlice, sig)
	if sigSeries == nil || len(macdSlice) < 2 {
		return MACDResult{}, false
	}
	last := len(macdSlice) - 1
	line := macdSlice[last]
	signal := sigSeries[last]
	hist := line - signal
	prevHist := macdSlice[last-1] - sigSeries[last-1]

	above := line > signal
	var cross string
	switch {
	case prevHist <= 0 && hist > 0:
		cross = "bullish_cross"
	case prevHist >= 0 && hist < 0:
		cross = "bearish_cross"
	case above:
		cross = "bullish_bias"
	default:
		cross = "bearish_bias"
	}
	return MACDResult{
		Line:            line,
		Signal:          signal,
		Histogram:       hist,
		Crossover:       cross,
		MACDAboveSignal: above,
	}, true
}
