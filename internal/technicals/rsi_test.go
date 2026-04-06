package technicals

import (
	"math"
	"testing"
)

func TestRSI_NoLosses(t *testing.T) {
	closes := make([]float64, 20)
	for i := range closes {
		closes[i] = 100
	}
	r, ok := RSI(closes, 14)
	if !ok {
		t.Fatal("expected ok")
	}
	// Implementation returns 100 when average loss is zero (no down closes).
	if math.Abs(r-100) > 1e-6 {
		t.Fatalf("want RSI 100 for monotonic flat-up zero-loss case, got %v", r)
	}
}

func TestRSI_Regime(t *testing.T) {
	if RSIRegime(75, true) != "overbought" {
		t.Fatal()
	}
	if RSIRegime(25, true) != "oversold" {
		t.Fatal()
	}
	if RSIRegime(50, true) != "neutral" {
		t.Fatal()
	}
	if RSIRegime(0, false) != "unavailable" {
		t.Fatal()
	}
}
