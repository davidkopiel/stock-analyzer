package news

// Engine is the 24/7 news monitoring daemon.
// It polls all configured sources every PollInterval, deduplicates articles,
// stores a rolling feed in Redis, and fires callbacks for trigger-keyword hits.

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/davidko/stock-analyzer/internal/cache"
	"github.com/davidko/stock-analyzer/internal/httpclient"
)

const (
	redisFeedKey   = "news:feed:v1"
	redisSeenPrefix = "news:seen:v1:"
)

// AlertCallback is called synchronously (in a goroutine) for each new item that
// contains a trigger keyword. The engine guarantees the callback is called at most
// once per article (dedup via Redis SetNX).
type AlertCallback func(ctx context.Context, item Item)

// Engine configuration.
type EngineConfig struct {
	PollInterval time.Duration
	FMPAPIKey    string
	MaxFeedItems int
	DedupTTL     time.Duration
	// WatchlistSymbols is refreshed before each poll cycle to tag HighPriority items.
	WatchlistSymbols func() []string
	// IsUndervalued checks whether a symbol currently satisfies the Graham undervalued criterion.
	IsUndervalued func(ctx context.Context, symbol string) bool
}

// Engine polls news sources and maintains a Redis-backed rolling feed.
type Engine struct {
	cfg        EngineConfig
	cache      *cache.Client
	httpClient *http.Client
	log        *slog.Logger
	onAlert    AlertCallback
}

// NewEngine constructs a news engine. onAlert may be nil.
func NewEngine(cfg EngineConfig, c *cache.Client, log *slog.Logger, onAlert AlertCallback) *Engine {
	if cfg.PollInterval < 30*time.Second {
		cfg.PollInterval = 60 * time.Second
	}
	if cfg.MaxFeedItems <= 0 {
		cfg.MaxFeedItems = 200
	}
	if cfg.DedupTTL <= 0 {
		cfg.DedupTTL = 24 * time.Hour
	}
	return &Engine{
		cfg:        cfg,
		cache:      c,
		httpClient: httpclient.New(20 * time.Second),
		log:        log,
		onAlert:    onAlert,
	}
}

// Run blocks until ctx is cancelled, polling all sources on each tick.
func (e *Engine) Run(ctx context.Context) {
	e.log.Info("news engine: starting", "interval", e.cfg.PollInterval)
	e.poll(ctx)

	t := time.NewTicker(e.cfg.PollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			e.log.Info("news engine: stopped")
			return
		case <-t.C:
			e.poll(ctx)
		}
	}
}

// LatestFeed returns the current rolling feed from Redis (newest-first).
func (e *Engine) LatestFeed(ctx context.Context) ([]Item, error) {
	var items []Item
	if err := e.cache.GetJSON(ctx, redisFeedKey, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// poll fetches all sources concurrently, deduplicates, updates the feed.
func (e *Engine) poll(ctx context.Context) {
	type result struct {
		items []Item
		src   string
		err   error
	}
	ch := make(chan result, 4)

	go func() {
		items, err := FetchMaya(ctx, e.httpClient)
		ch <- result{items, "maya", err}
	}()
	go func() {
		items, err := FetchBizportal(ctx, e.httpClient)
		ch <- result{items, "bizportal", err}
	}()
	go func() {
		items, err := FetchEDGAR(ctx, e.httpClient)
		ch <- result{items, "edgar", err}
	}()
	go func() {
		var syms []string
		if e.cfg.WatchlistSymbols != nil {
			syms = e.cfg.WatchlistSymbols()
		}
		items, err := FetchYahooNews(ctx, e.httpClient, syms)
		ch <- result{items, "yahoo", err}
	}()

	var fresh []Item
	for i := 0; i < 4; i++ {
		r := <-ch
		if r.err != nil {
			e.log.Warn("news engine: source error", "source", r.src, "err", r.err)
			continue
		}
		e.log.Info("news engine: fetched", "source", r.src, "count", len(r.items))
		fresh = append(fresh, r.items...)
	}

	if len(fresh) == 0 {
		return
	}

	// Deduplicate: only keep articles we haven't seen before.
	var novel []Item
	for _, item := range fresh {
		seenKey := redisSeenPrefix + item.ID
		ok, err := e.cache.SetNX(ctx, seenKey, e.cfg.DedupTTL)
		if err != nil {
			continue
		}
		if !ok {
			continue // already seen
		}
		// Annotate HighPriority: positive news + stock is currently undervalued.
		if item.Sentiment == SentimentPositive && item.Symbol != "" &&
			e.cfg.IsUndervalued != nil && e.cfg.IsUndervalued(ctx, item.Symbol) {
			item.HighPriority = true
		}
		novel = append(novel, item)
	}

	if len(novel) == 0 {
		return
	}

	e.log.Info("news engine: novel items", "count", len(novel))

	// Fire alert callbacks for trigger-keyword items.
	if e.onAlert != nil {
		for _, item := range novel {
			if item.Sentiment == SentimentPositive && len(item.Keywords) > 0 {
				item := item
				go e.onAlert(ctx, item)
			}
		}
	}

	// Merge novel items into the Redis feed (newest-first, capped at MaxFeedItems).
	e.updateFeed(ctx, novel)
}

func (e *Engine) updateFeed(ctx context.Context, novel []Item) {
	var existing []Item
	_ = e.cache.GetJSON(ctx, redisFeedKey, &existing)

	merged := append(novel, existing...)

	// Sort newest-first.
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].PublishedAt.After(merged[j].PublishedAt)
	})

	// Deduplicate by ID within the merged list.
	seen := make(map[string]struct{}, len(merged))
	deduped := merged[:0]
	for _, item := range merged {
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		deduped = append(deduped, item)
	}

	// Cap at max.
	if len(deduped) > e.cfg.MaxFeedItems {
		deduped = deduped[:e.cfg.MaxFeedItems]
	}

	if err := e.cache.SetJSON(ctx, redisFeedKey, deduped, 4*time.Hour); err != nil {
		e.log.Error("news engine: failed to persist feed", "err", err)
	}
}

// FilterBySymbols returns items from a feed matching any of the given symbols (case-insensitive).
func FilterBySymbols(items []Item, symbols []string) []Item {
	if len(symbols) == 0 {
		return items
	}
	set := make(map[string]struct{}, len(symbols))
	for _, s := range symbols {
		set[strings.ToUpper(s)] = struct{}{}
	}
	var out []Item
	for _, item := range items {
		if item.Symbol == "" {
			out = append(out, item)
			continue
		}
		if _, ok := set[strings.ToUpper(item.Symbol)]; ok {
			out = append(out, item)
		}
	}
	return out
}
