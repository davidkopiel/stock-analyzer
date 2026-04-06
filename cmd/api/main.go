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
	"github.com/davidko/stock-analyzer/internal/notifiers"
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
		log.Info("telegram alerts enabled for watchlist worker")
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
	srv := httpapi.NewServer(log, svc, wl, cfg)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	aw := worker.NewAlertWorker(cfg, rc, svc, wl, tg, log)
	go aw.Run(workerCtx)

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
