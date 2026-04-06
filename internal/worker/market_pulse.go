package worker

// MarketPulseWorker sends three scheduled Telegram summaries per trading day:
//   - Pre-market  (06:30 UTC / 09:30 Israel / 01:30 ET) — best opportunities
//   - Intraday    — immediate alerts on trigger-keyword news (fired by news engine callback)
//   - Post-market (17:00 UTC / 20:00 Israel / 12:00 ET) — portfolio performance summary
//
// It also runs the global screener daily and sends portfolio priority scans every 30 s.

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/config"
	"github.com/davidko/stock-analyzer/internal/news"
	"github.com/davidko/stock-analyzer/internal/notifiers"
	"github.com/davidko/stock-analyzer/internal/screener"
	"github.com/davidko/stock-analyzer/internal/store"
	"github.com/davidko/stock-analyzer/internal/technicals"
)

const (
	preMarketHourUTC  = 6
	preMarketMinUTC   = 30
	postMarketHourUTC = 17
	postMarketMinUTC  = 0

	dedupPremarket  = "pulse:sent:premarket:v1:"
	dedupPostmarket = "pulse:sent:postmarket:v1:"
	dedupNews       = "pulse:sent:news:v1:"
)

// MarketPulseWorker orchestrates all scheduled Market Pulse activities.
type MarketPulseWorker struct {
	cfg      config.Config
	cache    *cache.Client
	svc      *technicals.Service
	wl       *store.Watchlist
	tg       *notifiers.Telegram
	screener *screener.Service
	log      *slog.Logger
}

// NewMarketPulseWorker constructs the worker.
func NewMarketPulseWorker(
	cfg config.Config,
	c *cache.Client,
	svc *technicals.Service,
	wl *store.Watchlist,
	tg *notifiers.Telegram,
	scr *screener.Service,
	log *slog.Logger,
) *MarketPulseWorker {
	return &MarketPulseWorker{
		cfg:      cfg,
		cache:    c,
		svc:      svc,
		wl:       wl,
		tg:       tg,
		screener: scr,
		log:      log,
	}
}

// Run blocks until ctx is cancelled.
// It ticks every minute to check for scheduled events, and every PortfolioScanInterval
// to priority-scan portfolio stocks.
func (w *MarketPulseWorker) Run(ctx context.Context) {
	w.log.Info("market pulse worker: starting")

	minuteTicker := time.NewTicker(time.Minute)
	portfolioTicker := time.NewTicker(w.cfg.PortfolioScanInterval)
	screenerTicker := time.NewTicker(time.Hour) // hourly check; fires at configured UTC hour

	defer minuteTicker.Stop()
	defer portfolioTicker.Stop()
	defer screenerTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.log.Info("market pulse worker: stopped")
			return

		case t := <-minuteTicker.C:
			utc := t.UTC()
			w.checkScheduledMessages(ctx, utc)

		case <-portfolioTicker.C:
			w.scanPortfolio(ctx)

		case <-screenerTicker.C:
			utc := time.Now().UTC()
			if utc.Hour() == w.cfg.ScreenerRunHour && utc.Minute() < 5 {
				go w.runScreener(ctx)
			}
		}
	}
}

// OnNewsAlert is the AlertCallback wired into the news engine.
// Called for every novel article that contains trigger keywords.
func (w *MarketPulseWorker) OnNewsAlert(ctx context.Context, item news.Item) {
	if !w.tg.Enabled() {
		w.log.Info("pulse: news alert (telegram disabled)", "headline", item.Headline)
		return
	}
	dedupKey := dedupNews + item.ID
	ok, err := w.cache.SetNX(ctx, dedupKey, 4*time.Hour)
	if err != nil || !ok {
		return
	}

	priority := ""
	if item.HighPriority {
		priority = "🔥 HIGH PRIORITY BUY\n"
	}

	sym := ""
	if item.Symbol != "" {
		sym = fmt.Sprintf("[%s] ", item.Symbol)
	}

	msg := fmt.Sprintf(
		"📰 Market Pulse Alert\n%s%s%s\nSource: %s\nKeywords: %s\n%s",
		priority, sym, item.Headline,
		item.Source,
		strings.Join(item.Keywords, ", "),
		item.URL,
	)
	if err := w.tg.Send(ctx, msg); err != nil {
		w.log.Error("pulse: news alert send failed", "err", err)
	} else {
		w.log.Info("pulse: news alert sent", "symbol", item.Symbol, "headline", item.Headline)
	}
}

// checkScheduledMessages fires pre-market and post-market summaries at the right UTC time.
func (w *MarketPulseWorker) checkScheduledMessages(ctx context.Context, utc time.Time) {
	dateStr := utc.Format("2006-01-02")

	if utc.Hour() == preMarketHourUTC && utc.Minute() == preMarketMinUTC {
		dedupKey := dedupPremarket + dateStr
		if ok, _ := w.cache.SetNX(ctx, dedupKey, 20*time.Hour); ok {
			go w.sendPreMarketSummary(ctx)
		}
	}

	if utc.Hour() == postMarketHourUTC && utc.Minute() == postMarketMinUTC {
		dedupKey := dedupPostmarket + dateStr
		if ok, _ := w.cache.SetNX(ctx, dedupKey, 20*time.Hour); ok {
			go w.sendPostMarketSummary(ctx)
		}
	}
}

// sendPreMarketSummary builds and sends the pre-market opportunity digest.
func (w *MarketPulseWorker) sendPreMarketSummary(ctx context.Context) {
	if !w.tg.Enabled() {
		return
	}
	w.log.Info("pulse: sending pre-market summary")

	// Grab latest screener results.
	result, err := w.screener.GetLatest(ctx)
	if err != nil || result == nil || len(result.TopPicks) == 0 {
		_ = w.tg.Send(ctx, "🌅 Pre-Market Pulse\nNo screener data yet — run the screener first.")
		return
	}

	lines := []string{"🌅 Pre-Market Pulse — Best Opportunities Today\n"}
	for i, c := range result.TopPicks {
		mosStr := "—"
		if c.IntrinsicValue > 0 {
			mosStr = fmt.Sprintf("%.1f%% MOS", c.MarginsOfSafety)
		}
		lines = append(lines, fmt.Sprintf(
			"%d. %s (%s) | P/E %.1f | OPM %.1f%% | %s",
			i+1, c.Symbol, c.Exchange, c.PERatio, c.OperatingMarginPct, mosStr,
		))
	}
	lines = append(lines, fmt.Sprintf("\nScanned %d stocks · %d passed filters", result.TotalScanned, result.TotalPassed))

	if err := w.tg.Send(ctx, strings.Join(lines, "\n")); err != nil {
		w.log.Error("pulse: pre-market send failed", "err", err)
	}
}

// sendPostMarketSummary builds and sends the post-market portfolio performance digest.
func (w *MarketPulseWorker) sendPostMarketSummary(ctx context.Context) {
	if !w.tg.Enabled() {
		return
	}
	w.log.Info("pulse: sending post-market summary")

	symbols, err := w.wl.ListPortfolio(ctx)
	if err != nil || len(symbols) == 0 {
		// Fall back to full watchlist.
		symbols, err = w.wl.List(ctx)
		if err != nil || len(symbols) == 0 {
			_ = w.tg.Send(ctx, "🌆 Post-Market Pulse\nNo portfolio symbols tracked.")
			return
		}
	}

	lines := []string{"🌆 Post-Market Performance Summary\n"}
	for _, sym := range symbols {
		res, err := w.svc.AnalyzeModule1(ctx, sym)
		if err != nil {
			lines = append(lines, fmt.Sprintf("• %s — data unavailable", sym))
			continue
		}
		chg := res.CurrentData.ChangePercent
		sign := "+"
		if chg < 0 {
			sign = ""
		}
		rsiStr := "—"
		if res.TechnicalIndicators.RSI14 != nil {
			rsiStr = fmt.Sprintf("RSI %.0f", *res.TechnicalIndicators.RSI14)
		}
		mosStr := ""
		if res.ValueModels.Graham.MarginOfSafetyPct != nil {
			mosStr = fmt.Sprintf(" | MOS %.1f%%", *res.ValueModels.Graham.MarginOfSafetyPct)
		}
		lines = append(lines, fmt.Sprintf(
			"• %s %.2f %s%.2f%% | %s%s",
			sym, res.CurrentData.Price, sign, chg, rsiStr, mosStr,
		))
	}

	if err := w.tg.Send(ctx, strings.Join(lines, "\n")); err != nil {
		w.log.Error("pulse: post-market send failed", "err", err)
	}
}

// scanPortfolio performs priority analysis on portfolio stocks and fires alerts.
func (w *MarketPulseWorker) scanPortfolio(ctx context.Context) {
	symbols, err := w.wl.ListPortfolio(ctx)
	if err != nil || len(symbols) == 0 {
		return
	}
	for _, sym := range symbols {
		sym := sym
		go func() {
			res, err := w.svc.AnalyzeModule1(ctx, sym)
			if err != nil {
				return
			}
			// Fire alert if RSI oversold + undervalued (same logic as AlertWorker but for portfolio).
			if res.TechnicalIndicators.RSI14 == nil || res.ValueModels.Graham.IntrinsicValue == nil {
				return
			}
			rsi := *res.TechnicalIndicators.RSI14
			iv := *res.ValueModels.Graham.IntrinsicValue
			price := res.CurrentData.Price
			if rsi >= 35 || iv <= 0 || price >= iv*0.85 {
				return
			}
			dedupKey := "portfolio:alert:v1:" + sym
			ok, _ := w.cache.SetNX(ctx, dedupKey, 4*time.Hour)
			if !ok {
				return
			}
			msg := fmt.Sprintf(
				"⭐ Portfolio Alert\n%s\nPrice %.2f < Graham IV×0.85 (%.2f)\nRSI14=%.1f (oversold)\nIV=%.2f",
				sym, price, iv*0.85, rsi, iv,
			)
			if w.tg.Enabled() {
				_ = w.tg.Send(ctx, msg)
			}
			w.log.Info("pulse: portfolio buy signal", "symbol", sym)
		}()
	}
}

// runScreener runs the global screener and logs the result.
func (w *MarketPulseWorker) runScreener(ctx context.Context) {
	w.log.Info("pulse: running daily screener", "exchanges", w.cfg.ScreenerExchanges)
	result, err := w.screener.RunDaily(ctx, w.cfg.ScreenerExchanges, w.cfg.ScreenerLimit)
	if err != nil {
		w.log.Error("pulse: screener failed", "err", err)
		return
	}
	w.log.Info("pulse: screener done", "scanned", result.TotalScanned, "passed", result.TotalPassed, "top_picks", len(result.TopPicks))
}
