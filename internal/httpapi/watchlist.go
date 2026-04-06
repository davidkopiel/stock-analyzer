package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// WatchlistItem is one enriched row for the sidebar.
type WatchlistItem struct {
	Symbol            string   `json:"symbol"`
	Price             float64  `json:"price"`
	Currency          string   `json:"currency"`
	RSI14             *float64 `json:"rsi_14,omitempty"`
	IntrinsicValue    *float64 `json:"intrinsic_value,omitempty"`
	MarginOfSafetyPct *float64 `json:"margin_of_safety_pct,omitempty"`
	AnalyzeOK         bool     `json:"analyze_ok"`
	AnalyzeError      string   `json:"analyze_error,omitempty"`
}

// WatchlistResponse is GET /api/v1/watchlist.
type WatchlistResponse struct {
	Symbols []string        `json:"symbols"`
	Items   []WatchlistItem `json:"items"`
}

func watchlistJSONResponse(symbols []string, items []WatchlistItem) WatchlistResponse {
	if symbols == nil {
		symbols = []string{}
	}
	if items == nil {
		items = []WatchlistItem{}
	}
	return WatchlistResponse{Symbols: symbols, Items: items}
}

type watchlistPostBody struct {
	Symbol string `json:"symbol"`
	Action string `json:"action"` // add | remove
}

func (s *Server) handleWatchlistGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	symbols, err := s.wl.List(ctx)
	if err != nil {
		s.log.Error("watchlist list", "err", err)
		writeError(w, http.StatusInternalServerError, "watchlist read failed")
		return
	}
	items := s.enrichWatchlist(ctx, symbols)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(watchlistJSONResponse(symbols, items))
}

func (s *Server) enrichWatchlist(ctx context.Context, symbols []string) []WatchlistItem {
	if len(symbols) == 0 {
		return nil
	}
	conc := s.cfg.WatchlistWorkerConcurrency
	if conc < 1 {
		conc = 4
	}
	stagger := s.cfg.WatchlistWorkerStagger
	if stagger <= 0 {
		stagger = 120 * time.Millisecond
	}

	out := make([]WatchlistItem, len(symbols))
	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup

	for i, sym := range symbols {
		i, sym := i, sym
		wg.Add(1)
		sem <- struct{}{}
		time.Sleep(stagger)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			res, err := s.svc.AnalyzeModule1(ctx, sym)
			item := WatchlistItem{Symbol: sym}
			if err != nil {
				item.AnalyzeError = err.Error()
				out[i] = item
				return
			}
			item.AnalyzeOK = true
			item.Price = res.CurrentData.Price
			item.Currency = res.CurrentData.Currency
			item.RSI14 = res.TechnicalIndicators.RSI14
			item.IntrinsicValue = res.ValueModels.Graham.IntrinsicValue
			item.MarginOfSafetyPct = res.ValueModels.Graham.MarginOfSafetyPct
			out[i] = item
		}()
	}
	wg.Wait()
	return out
}

func (s *Server) handleWatchlistPost(w http.ResponseWriter, r *http.Request) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body")
		return
	}
	var req watchlistPostBody
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	sym := strings.TrimSpace(strings.ToUpper(req.Symbol))
	act := strings.ToLower(strings.TrimSpace(req.Action))
	if sym == "" || (act != "add" && act != "remove") {
		writeError(w, http.StatusBadRequest, `expected {"symbol":"AAPL","action":"add"|"remove"}`)
		return
	}

	ctx := r.Context()
	var symbols []string
	var opErr error
	switch act {
	case "add":
		symbols, opErr = s.wl.Add(ctx, sym)
	case "remove":
		symbols, opErr = s.wl.Remove(ctx, sym)
	}
	if opErr != nil {
		s.log.Error("watchlist mutate", "action", act, "symbol", sym, "err", opErr)
		writeError(w, http.StatusInternalServerError, "watchlist update failed")
		return
	}

	items := s.enrichWatchlist(ctx, symbols)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(watchlistJSONResponse(symbols, items))
}
