package fmp

// QuoteItem is one row from GET /stable/quote?symbol= (parsed with flexible JSON field names).
type QuoteItem struct {
	Symbol               string  `json:"symbol"`
	Price                float64 `json:"price"`
	Pe                   float64 `json:"pe"`
	Eps                  float64 `json:"eps"`
	ForwardEps           float64 `json:"forwardEps"`
	EarningsAnnouncement string  `json:"earningsAnnouncement"`
	MarketCap            float64 `json:"marketCap"`
	SharesOutstanding    float64 `json:"sharesOutstanding"`
}
