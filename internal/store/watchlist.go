package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/davidko/stock-analyzer/internal/cache"
)

const watchlistRedisKey = "app:watchlist:v1"

// Watchlist persists a de-duplicated, uppercased list of tickers in Redis.
type Watchlist struct {
	cache *cache.Client
}

// NewWatchlist builds a Redis-backed watchlist store.
func NewWatchlist(c *cache.Client) *Watchlist {
	return &Watchlist{cache: c}
}

// List returns tickers in stable sorted order.
func (w *Watchlist) List(ctx context.Context) ([]string, error) {
	var symbols []string
	err := w.cache.GetJSON(ctx, watchlistRedisKey, &symbols)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}
	return normalizeSymbols(symbols), nil
}

// Set replaces the entire watchlist (normalized).
func (w *Watchlist) Set(ctx context.Context, symbols []string) error {
	norm := normalizeSymbols(symbols)
	return w.cache.SetJSONPersist(ctx, watchlistRedisKey, norm)
}

// Add appends a symbol if not present.
func (w *Watchlist) Add(ctx context.Context, symbol string) ([]string, error) {
	cur, err := w.List(ctx)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(strings.ToUpper(symbol))
	if s == "" {
		return cur, fmt.Errorf("empty symbol")
	}
	for _, x := range cur {
		if x == s {
			return cur, nil
		}
	}
	next := append(append([]string(nil), cur...), s)
	sort.Strings(next)
	if err := w.Set(ctx, next); err != nil {
		return nil, err
	}
	return next, nil
}

// Remove deletes a symbol.
func (w *Watchlist) Remove(ctx context.Context, symbol string) ([]string, error) {
	cur, err := w.List(ctx)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(strings.ToUpper(symbol))
	out := make([]string, 0, len(cur))
	for _, x := range cur {
		if x != s {
			out = append(out, x)
		}
	}
	if err := w.Set(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func normalizeSymbols(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(strings.ToUpper(s))
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
