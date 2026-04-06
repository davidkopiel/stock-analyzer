package technicals

const defaultGrahamGrowthPct = 5.0

// GrahamIntrinsicValueClassic uses Graham's revised formula from later editions:
// V = EPS × (8.5 + 2g), where g is expected annual growth rate in percent (e.g. 7 for 7%).
// Returns intrinsic value and the growth rate actually used (percent points).
func GrahamIntrinsicValueClassic(eps, growthPct float64) float64 {
	if eps <= 0 {
		return 0
	}
	return eps * (8.5 + 2*growthPct)
}

// MarginOfSafetyPct is (IV - price) / IV × 100 when IV > 0.
func MarginOfSafetyPct(intrinsic, price float64) (float64, bool) {
	if intrinsic <= 0 || price <= 0 {
		return 0, false
	}
	return (intrinsic - price) / intrinsic * 100, true
}

// GrowthPctFromYahooDecimal converts Yahoo's typical decimal growth (e.g. 0.12 = 12%) to percent points.
func GrowthPctFromYahooDecimal(d float64) float64 {
	if d > -1 && d < 1 && d != 0 {
		return d * 100
	}
	return d
}
