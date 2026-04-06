package technicals

import (
	"math"
	"testing"
)

func TestMACD_TrendUp(t *testing.T) {
	closes := make([]float64, 60)
	for i := range closes {
		closes[i] = 10 + float64(i)*0.05
	}
	m, ok := MACD(closes)
	if !ok {
		t.Fatal("expected ok")
	}
	if math.Abs(m.Line) < 1e-9 && math.Abs(m.Signal) < 1e-9 {
		t.Fatalf("expected non-trivial MACD, got line=%v signal=%v", m.Line, m.Signal)
	}
}
