package technicals

import (
	"context"
	"strings"

	"github.com/davidko/stock-analyzer/internal/market/fmp"
)

// SearchSymbols proxies FMP /stable/search-symbol for autocomplete.
func (s *Service) SearchSymbols(ctx context.Context, query string) ([]fmp.SymbolSearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []fmp.SymbolSearchHit{}, nil
	}
	return s.fmp.SearchSymbol(ctx, q)
}
