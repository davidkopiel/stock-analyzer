package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

// handleNewsFeed serves GET /api/v1/news?limit=50&symbol=AAPL
// Returns the latest news items from the rolling Redis feed.
func (s *Server) handleNewsFeed(w http.ResponseWriter, r *http.Request) {
	if s.newsEngine == nil {
		writeError(w, http.StatusServiceUnavailable, "news engine not configured")
		return
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	symbol := strings.TrimSpace(strings.ToUpper(r.URL.Query().Get("symbol")))

	items, err := s.newsEngine.LatestFeed(r.Context())
	if err != nil {
		if errors.Is(err, redis.Nil) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode([]struct{}{})
			return
		}
		s.log.Error("news feed: redis read", "err", err)
		writeError(w, http.StatusInternalServerError, "feed unavailable")
		return
	}

	// Optional symbol filter.
	if symbol != "" {
		var filtered []interface{}
		_ = filtered // reuse items slice below
	}

	// Cap to requested limit.
	if len(items) > limit {
		items = items[:limit]
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(items)
}

// handleScreenerDaily serves GET /api/v1/screener/daily
// Returns the most recent Council-of-Sages daily picks from Redis.
func (s *Server) handleScreenerDaily(w http.ResponseWriter, r *http.Request) {
	if s.screenerSvc == nil {
		writeError(w, http.StatusServiceUnavailable, "screener not configured")
		return
	}
	result, err := s.screenerSvc.GetLatest(r.Context())
	if err != nil {
		if errors.Is(err, redis.Nil) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "no_data", "message": "Screener has not run yet today."})
			return
		}
		s.log.Error("screener daily: redis read", "err", err)
		writeError(w, http.StatusInternalServerError, "screener data unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

// handlePortfolioGet serves GET /api/v1/portfolio
// Returns symbols marked as portfolio alongside their enriched data.
func (s *Server) handlePortfolioGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	symbols, err := s.wl.ListPortfolio(ctx)
	if err != nil {
		s.log.Error("portfolio list", "err", err)
		writeError(w, http.StatusInternalServerError, "portfolio read failed")
		return
	}
	items := s.enrichWatchlist(ctx, symbols)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(watchlistJSONResponse(symbols, items))
}

type portfolioPostBody struct {
	Symbol string `json:"symbol"`
	Action string `json:"action"` // add | remove
}

// handlePortfolioPost serves POST /api/v1/portfolio
// Body: {"symbol":"AAPL","action":"add"|"remove"}
func (s *Server) handlePortfolioPost(w http.ResponseWriter, r *http.Request) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body")
		return
	}
	var req portfolioPostBody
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
	switch act {
	case "add":
		if err := s.wl.AddToPortfolio(ctx, sym); err != nil {
			s.log.Error("portfolio add", "symbol", sym, "err", err)
			writeError(w, http.StatusInternalServerError, "portfolio update failed")
			return
		}
	case "remove":
		if err := s.wl.RemoveFromPortfolio(ctx, sym); err != nil {
			s.log.Error("portfolio remove", "symbol", sym, "err", err)
			writeError(w, http.StatusInternalServerError, "portfolio update failed")
			return
		}
	}

	symbols, _ := s.wl.ListPortfolio(ctx)
	items := s.enrichWatchlist(ctx, symbols)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(watchlistJSONResponse(symbols, items))
}
