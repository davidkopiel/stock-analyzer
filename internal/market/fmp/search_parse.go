package fmp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// ParseSearchSymbolResponse decodes /stable/search-symbol JSON (array of objects).
func ParseSearchSymbolResponse(body []byte) ([]SymbolSearchHit, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, fmt.Errorf("fmp: empty search body")
	}
	if body[0] != '[' {
		return nil, fmt.Errorf("fmp: unexpected search-symbol json")
	}
	var raw []map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("fmp: search-symbol: %w", err)
	}
	out := make([]SymbolSearchHit, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, m := range raw {
		if m == nil {
			continue
		}
		sym := strings.TrimSpace(stringFromMap(m, "symbol", "Symbol"))
		if sym == "" {
			continue
		}
		key := strings.ToUpper(sym)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		name := stringFromMap(m, "name", "companyName", "Name")
		ex := stringFromMap(m, "stockExchange", "exchangeShortName", "exchange", "Exchange")
		out = append(out, SymbolSearchHit{Symbol: key, Name: name, Exchange: ex})
	}
	return out, nil
}
