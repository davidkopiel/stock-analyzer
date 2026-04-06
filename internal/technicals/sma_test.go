package technicals

import (
	"math"
	"testing"
)

func TestSMA(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got, ok := SMA(v, 10)
	if !ok {
		t.Fatal("expected ok")
	}
	if math.Abs(got-5.5) > 1e-9 {
		t.Fatalf("got %v want 5.5", got)
	}
	_, ok = SMA(v[:3], 10)
	if ok {
		t.Fatal("expected not ok for short series")
	}
}
