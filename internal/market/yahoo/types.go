package yahoo

// ChartResponse is a minimal subset of Yahoo chart v8 JSON.
type ChartResponse struct {
	Chart Chart `json:"chart"`
}

type Chart struct {
	Result []ChartResult `json:"result"`
	Error  *ChartError   `json:"error"`
}

type ChartError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type ChartResult struct {
	Meta        ChartMeta        `json:"meta"`
	Timestamp   []int64          `json:"timestamp"`
	Indicators  ChartIndicators  `json:"indicators"`
}

type ChartMeta struct {
	Symbol             string  `json:"symbol"`
	Currency           string  `json:"currency"`
	RegularMarketPrice float64 `json:"regularMarketPrice"`
	ChartPreviousClose float64 `json:"chartPreviousClose"`
}

type ChartIndicators struct {
	Quote []QuoteRow `json:"quote"`
}

type QuoteRow struct {
	Close   []*float64 `json:"close"`
	Volume  []*int64   `json:"volume"`
	Open    []*float64 `json:"open"`
	High    []*float64 `json:"high"`
	Low     []*float64 `json:"low"`
}
