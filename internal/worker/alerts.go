package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/notifiers"
	"github.com/davidko/stock-analyzer/internal/store"
	"github.com/davidko/stock-analyzer/internal/technicals"
)

const alertDedupKeyPrefix = "app:alert:sent:v1:"

// AlertWorker scans the watchlist on an interval and sends Telegram alerts on buy signals.
type AlertWorker struct {
	cfg   config.Config
	cache *cache.Client
	svc   *technicals.Service
	wl    *store.Watchlist
	tg    *notifiers.Telegram
	log   *slog.Logger
}

// NewAlertWorker constructs a background scanner.
func NewAlertWorker(cfg config.Config, c *cache.Client, svc *technicals.Service, wl *store.Watchlist, tg *notifiers.Telegram, log *slog.Logger) *AlertWorker {
	return &AlertWorker{cfg: cfg, cache: c, svc: svc, wl: wl, tg: tg, log: log}
}

// Run blocks until ctx is cancelled, ticking at cfg.WatchlistWorkerInterval.
func (w *AlertWorker) Run(ctx context.Context) {
	interval := w.cfg.WatchlistWorkerInterval
	if interval < time.Minute {
		interval = 10 * time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()

	w.scan(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.scan(ctx)
		}
	}
}

func (w *AlertWorker) scan(ctx context.Context) {
	symbols, err := w.wl.List(ctx)
	if err != nil {
		w.log.Error("watchlist worker: list failed", "err", err)
		return
	}
	if len(symbols) == 0 {
		return
	}

	conc := w.cfg.WatchlistWorkerConcurrency
	if conc < 1 {
		conc = 4
	}
	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup
	stagger := w.cfg.WatchlistWorkerStagger
	if stagger < 0 {
		stagger = 0
	}

	for _, sym := range symbols {
		sym := sym
		wg.Add(1)
		sem <- struct{}{}
		if stagger > 0 {
			time.Sleep(stagger)
		}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			w.analyzeOne(ctx, sym)
		}()
	}
	wg.Wait()
}

func (w *AlertWorker) analyzeOne(ctx context.Context, symbol string) {
	res, err := w.svc.AnalyzeModule1(ctx, symbol)
	if err != nil {
		w.log.Warn("watchlist worker: analyze failed", "symbol", symbol, "err", err)
		return
	}

	price := res.CurrentData.Price
	var rsi float64
	var hasRSI bool
	if res.TechnicalIndicators.RSI14 != nil {
		rsi = *res.TechnicalIndicators.RSI14
		hasRSI = true
	}
	var iv float64
	var hasIV bool
	if res.ValueModels.Graham.IntrinsicValue != nil && *res.ValueModels.Graham.IntrinsicValue > 0 {
		iv = *res.ValueModels.Graham.IntrinsicValue
		hasIV = true
	}

	if !hasRSI || !hasIV {
		return
	}
	if rsi >= 35 {
		return
	}
	threshold := iv * 0.85
	if price >= threshold {
		return
	}

	dedupKey := alertDedupKeyPrefix + symbol
	ok, err := w.cache.SetNX(ctx, dedupKey, w.cfg.WatchlistAlertDedupTTL)
	if err != nil {
		w.log.Warn("watchlist worker: dedup setnx failed", "symbol", symbol, "err", err)
		return
	}
	if !ok {
		return
	}

	msg := fmt.Sprintf(
		"Buy signal (Module 3)\n%s\nPrice %.2f < Graham IV×0.85 (%.2f)\nRSI14=%.2f (<35)\nIV=%.2f",
		symbol, price, threshold, rsi, iv,
	)

	if !w.tg.Enabled() {
		w.log.Info("watchlist worker: buy signal (telegram not configured)", "symbol", symbol, "msg", msg)
		return
	}

	if err := w.tg.Send(ctx, msg); err != nil {
		w.log.Error("watchlist worker: telegram send failed", "symbol", symbol, "err", err)
		_ = w.cache.Del(ctx, dedupKey)
		return
	}
	w.log.Info("watchlist worker: telegram alert sent", "symbol", symbol)
}
