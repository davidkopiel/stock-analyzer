package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/httpapi"
	"github.com/davidko/stock-analyzer/internal/market/fmp"
	"github.com/davidko/stock-analyzer/internal/market/yahoo"
	"github.com/davidko/stock-analyzer/internal/news"
	"github.com/davidko/stock-analyzer/internal/notifiers"
	"github.com/davidko/stock-analyzer/internal/screener"
	"github.com/davidko/stock-analyzer/internal/store"
	"github.com/davidko/stock-analyzer/internal/technicals"
	"github.com/davidko/stock-analyzer/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if cfg.FMPAPIKey == "" {
		log.Warn("FMP_API_KEY is empty — FMP /stable/quote (EPS, Graham) and /stable/search-symbol will fail until set.")
	} else {
		log.Info("fmp api key configured")
	}

	tg := notifiers.NewTelegram(cfg.TelegramBotToken, cfg.TelegramChatID)
	if tg.Enabled() {
		log.Info("telegram alerts enabled")
	} else {
		log.Info("telegram alerts disabled (set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID to enable)")
	}

	rc := cache.New(cfg.RedisAddr)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rc.Ping(ctx); err != nil {
		log.Error("redis ping failed", "addr", cfg.RedisAddr, "err", err)
		os.Exit(1)
	}
	defer rc.Close()

	yClient := yahoo.NewClient(cfg.YahooUserAgent)
	fmpClient := fmp.NewClient(cfg.FMPAPIKey)
	svc := technicals.NewService(cfg, rc, yClient, fmpClient)
	wl := store.NewWatchlist(rc)

	// --- Screener service ---
	screenerSvc := screener.NewService(cfg.FMPAPIKey, rc, svc, log)

	// --- Market Pulse worker (pre/post-market Telegram, portfolio priority scan, screener trigger) ---
	pulseWorker := worker.NewMarketPulseWorker(cfg, rc, svc, wl, tg, screenerSvc, log)

	// --- News engine ---
	newsEngine := news.NewEngine(news.EngineConfig{
		PollInterval: cfg.NewsPollInterval,
		FMPAPIKey:    cfg.FMPAPIKey,
		MaxFeedItems: cfg.NewsFeedMaxItems,
		DedupTTL:     cfg.NewsDedupTTL,
		WatchlistSymbols: func() []string {
			syms, _ := wl.List(context.Background())
			return syms
		},
		IsUndervalued: func(ctx context.Context, symbol string) bool {
			res, err := svc.AnalyzeModule1(ctx, symbol)
			if err != nil {
				return false
			}
			if res.ValueModels.Graham.MarginOfSafetyPct == nil {
				return false
			}
			return *res.ValueModels.Graham.MarginOfSafetyPct > 0
		},
	}, rc, log, pulseWorker.OnNewsAlert)

	// --- HTTP server ---
	srv := httpapi.NewServer(log, svc, wl, cfg, newsEngine, screenerSvc)

	// --- Legacy alert worker (watchlist buy signals) ---
	aw := worker.NewAlertWorker(cfg, rc, svc, wl, tg, log)

	// --- Universe alert worker (buy signals for the full 65-stock screener universe) ---
	uaw := worker.NewUniverseAlertWorker(cfg, rc, svc, tg, log)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	go aw.Run(workerCtx)
	go uaw.Run(workerCtx)
	go newsEngine.Run(workerCtx)
	go pulseWorker.Run(workerCtx)

	// Kick off initial screener run in background (won't block startup).
	go func() {
		// Small delay to let everything initialise.
		time.Sleep(10 * time.Second)
		screenerSvc.RunDaily(workerCtx, cfg.ScreenerExchanges, cfg.ScreenerLimit) //nolint:errcheck
	}()

	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       90 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server", "err", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	workerCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
	}
	log.Info("stopped")
}
