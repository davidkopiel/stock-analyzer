package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/news"
	"github.com/davidko/stock-analyzer/internal/screener"
	"github.com/davidko/stock-analyzer/internal/store"
	"github.com/davidko/stock-analyzer/internal/technicals"
)

// Server is the HTTP API for the MVP.
type Server struct {
	log        *slog.Logger
	svc        *technicals.Service
	wl         *store.Watchlist
	cfg        config.Config
	newsEngine *news.Engine
	screenerSvc *screener.Service
	mux        chi.Router
}

// NewServer wires routes and middleware.
func NewServer(log *slog.Logger, svc *technicals.Service, wl *store.Watchlist, cfg config.Config, newsEng *news.Engine, scr *screener.Service) *Server {
	if log == nil {
		log = slog.Default()
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(90 * time.Second))

	s := &Server{log: log, svc: svc, wl: wl, cfg: cfg, newsEngine: newsEng, screenerSvc: scr, mux: r}

	r.Use(corsMiddleware)

	r.Get("/healthz", s.handleHealthz)
	r.Get("/v1/analyze", s.handleAnalyze)

	r.Route("/api", func(r chi.Router) {
		r.Get("/v1/quote", s.handleQuote)
		r.Get("/v1/analyze", s.handleModule1Analyze)
		r.Get("/v1/search", s.handleSymbolSearch)
		r.Get("/v1/watchlist", s.handleWatchlistGet)
		r.Post("/v1/watchlist", s.handleWatchlistPost)
		// Market Pulse endpoints.
		r.Get("/v1/news", s.handleNewsFeed)
		r.Get("/v1/screener/daily", s.handleScreenerDaily)
		r.Get("/v1/portfolio", s.handlePortfolioGet)
		r.Post("/v1/portfolio", s.handlePortfolioPost)
	})

	return s
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// QuoteResponse is a slim payload for the frontend MVP.
type QuoteResponse struct {
	Symbol              string  `json:"symbol"`
	Currency            string  `json:"currency"`
	Price               float64 `json:"price"`
	ChangePercent       float64 `json:"change_percent"`
	DailyChangePercent  float64 `json:"daily_change_percent"`
	Volume              int64   `json:"volume"`
	AsOf                string  `json:"as_of"`
	Cached              bool    `json:"cached"`
}

func (s *Server) handleQuote(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = config.DefaultTicker()
	}

	out, err := s.svc.Analyze(r.Context(), symbol)
	if err != nil {
		s.log.Error("quote failed", "symbol", symbol, "err", err)
		writeError(w, http.StatusBadGateway, "upstream or data error")
		return
	}

	q := QuoteResponse{
		Symbol:             out.Symbol,
		Currency:           out.Currency,
		Price:              out.Price,
		ChangePercent:      out.ChangePercent,
		DailyChangePercent: out.ChangePercent,
		Volume:             out.Volume,
		AsOf:               out.AsOf.Format(time.RFC3339),
		Cached:             out.Cached,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(q); err != nil {
		s.log.Error("encode quote", "err", err)
	}
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = config.DefaultTicker()
	}

	out, err := s.svc.Analyze(r.Context(), symbol)
	if err != nil {
		s.log.Error("analyze failed", "symbol", symbol, "err", err)
		writeError(w, http.StatusBadGateway, "upstream or data error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(out); err != nil {
		s.log.Error("encode response", "err", err)
	}
}

// SymbolSearchRow is one autocomplete hit from GET /api/v1/search.
type SymbolSearchRow struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
}

func (s *Server) handleSymbolSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("query"))
	w.Header().Set("Content-Type", "application/json")
	if q == "" {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode([]SymbolSearchRow{})
		return
	}

	hits, err := s.svc.SearchSymbols(r.Context(), q)
	if err != nil {
		s.log.Error("symbol search failed", "query", q, "err", err)
		writeError(w, http.StatusBadGateway, "search failed")
		return
	}

	out := make([]SymbolSearchRow, 0, len(hits))
	for _, h := range hits {
		out = append(out, SymbolSearchRow{
			Symbol:   h.Symbol,
			Name:     h.Name,
			Exchange: h.Exchange,
		})
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(out); err != nil {
		s.log.Error("encode search", "err", err)
	}
}

func (s *Server) handleModule1Analyze(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = config.DefaultTicker()
	}

	out, err := s.svc.AnalyzeModule1(r.Context(), symbol)
	if err != nil {
		s.log.Error("module1 analyze failed", "symbol", symbol, "err", err)
		writeError(w, http.StatusBadGateway, "upstream or data error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(out); err != nil {
		s.log.Error("encode module1", "err", err)
	}
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
