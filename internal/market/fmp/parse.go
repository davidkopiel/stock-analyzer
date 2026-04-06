package fmp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// ParseQuoteResponse decodes FMP /stable/quote JSON (array or single object) with tolerant field names.
func ParseQuoteResponse(body []byte) ([]QuoteItem, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, fmt.Errorf("fmp: empty quote body")
	}
	switch body[0] {
	case '[':
		var raw []map[string]any
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("fmp: quote array: %w", err)
		}
		out := make([]QuoteItem, 0, len(raw))
		for _, m := range raw {
			if m == nil {
				continue
			}
			out = append(out, quoteItemFromMap(m))
		}
		return out, nil
	case '{':
		var m map[string]any
		if err := json.Unmarshal(body, &m); err != nil {
			return nil, fmt.Errorf("fmp: quote object: %w", err)
		}
		return []QuoteItem{quoteItemFromMap(m)}, nil
	default:
		return nil, fmt.Errorf("fmp: unexpected quote json")
	}
}

func quoteItemFromMap(m map[string]any) QuoteItem {
	if m == nil {
		return QuoteItem{}
	}
	return QuoteItem{
		Symbol:               stringFromMap(m, "symbol", "Symbol", "ticker"),
		Price:                floatFromMap(m, "price", "Price", "currentPrice", "c"),
		Pe:                   floatFromMap(m, "pe", "peRatio", "priceEarningsRatio", "Pe", "PERatio", "peTTM"),
		Eps:                  floatFromMap(m, "eps", "EPS", "earningsPerShare", "earningsPerShareTTM", "earningsPerShareTtm", "trailingEps", "epsDiluted", "epsdiluted", "ttmEps"),
		ForwardEps:           floatFromMap(m, "forwardEps", "forwardEPS", "estimatedEps"),
		EarningsAnnouncement: stringFromMap(m, "earningsAnnouncement", "EarningsAnnouncement"),
		MarketCap:            floatFromMap(m, "marketCap", "MarketCap", "mktCap"),
		SharesOutstanding:    floatFromMap(m, "sharesOutstanding", "SharesOutstanding"),
	}
}

func stringFromMap(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

func floatFromMap(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if f, ok := toFloat64(v); ok {
				return f
			}
		}
	}
	return 0
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		if x == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}
