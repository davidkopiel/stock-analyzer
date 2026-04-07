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
	"github.com/davidko/stock-analyzer/internal/screener"
	"github.com/davidko/stock-analyzer/internal/technicals"
)

const universeAlertDedupKeyPrefix = "universe:alert:v1:"

// UniverseAlertWorker scans every ticker in the screener universe on an interval
// and sends Telegram buy-signal alerts when RSI14 < 35 AND price < Graham IV × 0.85.
// Unlike AlertWorker it does not require the stock to be on the user's watchlist.
type UniverseAlertWorker struct {
	cfg   config.Config
	cache *cache.Client
	svc   *technicals.Service
	tg    *notifiers.Telegram
	log   *slog.Logger
}

// NewUniverseAlertWorker constructs the worker.
func NewUniverseAlertWorker(
	cfg config.Config,
	c *cache.Client,
	svc *technicals.Service,
	tg *notifiers.Telegram,
	log *slog.Logger,
) *UniverseAlertWorker {
	return &UniverseAlertWorker{cfg: cfg, cache: c, svc: svc, tg: tg, log: log}
}

// Run blocks until ctx is cancelled, ticking at cfg.UniverseAlertInterval.
func (w *UniverseAlertWorker) Run(ctx context.Context) {
	interval := w.cfg.UniverseAlertInterval
	if interval < 30*time.Minute {
		interval = 30 * time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()

	w.log.Info("universe alert worker: starting", "interval", interval, "tickers", len(screener.AllTickers()))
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

func (w *UniverseAlertWorker) scan(ctx context.Context) {
	symbols := screener.AllTickers()
	if len(symbols) == 0 {
		return
	}

	conc := w.cfg.UniverseAlertConcurrency
	if conc < 1 {
		conc = 5
	}
	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup

	stagger := w.cfg.UniverseAlertStagger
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
	w.log.Info("universe alert worker: scan complete", "symbols", len(symbols))
}

func (w *UniverseAlertWorker) analyzeOne(ctx context.Context, symbol string) {
	res, err := w.svc.AnalyzeModule1(ctx, symbol)
	if err != nil {
		w.log.Warn("universe alert worker: analyze failed", "symbol", symbol, "err", err)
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

	dedupKey := universeAlertDedupKeyPrefix + symbol
	ok, err := w.cache.SetNX(ctx, dedupKey, w.cfg.UniverseAlertDedupTTL)
	if err != nil {
		w.log.Warn("universe alert worker: dedup setnx failed", "symbol", symbol, "err", err)
		return
	}
	if !ok {
		return
	}

	msg := fmt.Sprintf(
		"Universe Buy Signal\n%s\nPrice %.2f < Graham IV×0.85 (%.2f)\nRSI14=%.2f (<35)\nIV=%.2f",
		symbol, price, threshold, rsi, iv,
	)

	if !w.tg.Enabled() {
		w.log.Info("universe alert worker: buy signal (telegram not configured)", "symbol", symbol, "msg", msg)
		return
	}

	if err := w.tg.Send(ctx, msg); err != nil {
		w.log.Error("universe alert worker: telegram send failed", "symbol", symbol, "err", err)
		_ = w.cache.Del(ctx, dedupKey)
		return
	}
	w.log.Info("universe alert worker: telegram alert sent", "symbol", symbol)
}
