package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultSymbol = "FROG"

// Config holds process configuration loaded from the environment.
type Config struct {
	RedisAddr        string
	HTTPAddr         string
	YahooUserAgent   string
	// ScrapeUserAgent is an optional browser-like UA for Zacks scraping (falls back to YahooUserAgent).
	ScrapeUserAgent string
	QuoteCacheTTL    time.Duration
	HistoryCacheTTL  time.Duration
	YahooChartRange    string
	YahooChartInterval string
	YahooAnalyzeRange    string
	YahooAnalyzeInterval string
	SMAPeriod            int
	// FMPAPIKey is the Financial Modeling Prep API key (fundamentals / Graham inputs).
	FMPAPIKey string
	// Telegram (Module 3 alerts)
	TelegramBotToken string
	TelegramChatID   string
	// Watchlist background worker
	WatchlistWorkerInterval      time.Duration
	WatchlistWorkerConcurrency   int
	WatchlistWorkerStagger       time.Duration
	WatchlistAlertDedupTTL       time.Duration
	// Portfolio priority scanning (subset of watchlist)
	PortfolioScanInterval time.Duration
	// News engine
	NewsPollInterval  time.Duration
	NewsFeedMaxItems  int
	NewsDedupTTL      time.Duration
	// Global screener
	ScreenerRunHour  int      // UTC hour to run daily screener (0–23)
	ScreenerExchanges []string // e.g. ["NYSE","NASDAQ","TLV"]
	ScreenerLimit    int      // max stocks per exchange
	// Universe alert worker
	UniverseAlertInterval    time.Duration
	UniverseAlertConcurrency int
	UniverseAlertStagger     time.Duration
	UniverseAlertDedupTTL    time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		RedisAddr:          getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		YahooUserAgent: getEnv("YAHOO_USER_AGENT", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"),
		ScrapeUserAgent:    getEnv("SCRAPE_USER_AGENT", ""),
		FMPAPIKey:          getEnv("FMP_API_KEY", ""),
		TelegramBotToken:   getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID:     getEnv("TELEGRAM_CHAT_ID", ""),
		YahooChartRange:      getEnv("YAHOO_CHART_RANGE", "1mo"),
		YahooChartInterval:   getEnv("YAHOO_CHART_INTERVAL", "1d"),
		YahooAnalyzeRange:    getEnv("YAHOO_ANALYZE_RANGE", "6mo"),
		YahooAnalyzeInterval: getEnv("YAHOO_ANALYZE_INTERVAL", "1d"),
		SMAPeriod:            10,
	}

	var err error
	cfg.QuoteCacheTTL, err = parseDurationEnv("QUOTE_CACHE_TTL", 45*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("QUOTE_CACHE_TTL: %w", err)
	}
	cfg.HistoryCacheTTL, err = parseDurationEnv("HISTORY_CACHE_TTL", 10*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("HISTORY_CACHE_TTL: %w", err)
	}
	if p := os.Getenv("SMA_PERIOD"); p != "" {
		n, convErr := strconv.Atoi(p)
		if convErr != nil || n < 1 {
			return Config{}, fmt.Errorf("SMA_PERIOD must be a positive integer")
		}
		cfg.SMAPeriod = n
	}

	cfg.WatchlistWorkerInterval, err = parseDurationEnv("WATCHLIST_WORKER_INTERVAL", 10*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("WATCHLIST_WORKER_INTERVAL: %w", err)
	}
	cfg.WatchlistWorkerStagger, err = parseDurationEnv("WATCHLIST_WORKER_STAGGER", 150*time.Millisecond)
	if err != nil {
		return Config{}, fmt.Errorf("WATCHLIST_WORKER_STAGGER: %w", err)
	}
	cfg.WatchlistAlertDedupTTL, err = parseDurationEnv("WATCHLIST_ALERT_DEDUP_TTL", 8*time.Hour)
	if err != nil {
		return Config{}, fmt.Errorf("WATCHLIST_ALERT_DEDUP_TTL: %w", err)
	}
	cfg.WatchlistWorkerConcurrency = 4
	if v := strings.TrimSpace(os.Getenv("WATCHLIST_WORKER_CONCURRENCY")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 {
			return Config{}, fmt.Errorf("WATCHLIST_WORKER_CONCURRENCY must be a positive integer")
		}
		cfg.WatchlistWorkerConcurrency = n
	}

	// Portfolio priority scanning.
	cfg.PortfolioScanInterval, err = parseDurationEnv("PORTFOLIO_SCAN_INTERVAL", 30*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("PORTFOLIO_SCAN_INTERVAL: %w", err)
	}

	// News engine.
	cfg.NewsPollInterval, err = parseDurationEnv("NEWS_POLL_INTERVAL", 60*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("NEWS_POLL_INTERVAL: %w", err)
	}
	cfg.NewsFeedMaxItems = 200
	if v := strings.TrimSpace(os.Getenv("NEWS_FEED_MAX_ITEMS")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 {
			return Config{}, fmt.Errorf("NEWS_FEED_MAX_ITEMS must be a positive integer")
		}
		cfg.NewsFeedMaxItems = n
	}
	cfg.NewsDedupTTL, err = parseDurationEnv("NEWS_DEDUP_TTL", 24*time.Hour)
	if err != nil {
		return Config{}, fmt.Errorf("NEWS_DEDUP_TTL: %w", err)
	}

	// Global screener.
	cfg.ScreenerRunHour = 6
	if v := strings.TrimSpace(os.Getenv("SCREENER_RUN_HOUR")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 0 || n > 23 {
			return Config{}, fmt.Errorf("SCREENER_RUN_HOUR must be 0–23")
		}
		cfg.ScreenerRunHour = n
	}
	cfg.ScreenerExchanges = []string{"NYSE", "NASDAQ", "TLV"}
	if v := strings.TrimSpace(os.Getenv("SCREENER_EXCHANGES")); v != "" {
		var parsed []string
		for _, e := range strings.Split(v, ",") {
			if t := strings.TrimSpace(strings.ToUpper(e)); t != "" {
				parsed = append(parsed, t)
			}
		}
		if len(parsed) > 0 {
			cfg.ScreenerExchanges = parsed
		}
	}
	cfg.ScreenerLimit = 500
	if v := strings.TrimSpace(os.Getenv("SCREENER_LIMIT")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 {
			return Config{}, fmt.Errorf("SCREENER_LIMIT must be a positive integer")
		}
		cfg.ScreenerLimit = n
	}

	// Universe alert worker.
	cfg.UniverseAlertInterval, err = parseDurationEnv("UNIVERSE_ALERT_INTERVAL", 30*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("UNIVERSE_ALERT_INTERVAL: %w", err)
	}
	cfg.UniverseAlertStagger, err = parseDurationEnv("UNIVERSE_ALERT_STAGGER", 200*time.Millisecond)
	if err != nil {
		return Config{}, fmt.Errorf("UNIVERSE_ALERT_STAGGER: %w", err)
	}
	cfg.UniverseAlertDedupTTL, err = parseDurationEnv("UNIVERSE_ALERT_DEDUP_TTL", 12*time.Hour)
	if err != nil {
		return Config{}, fmt.Errorf("UNIVERSE_ALERT_DEDUP_TTL: %w", err)
	}
	cfg.UniverseAlertConcurrency = 5
	if v := strings.TrimSpace(os.Getenv("UNIVERSE_ALERT_CONCURRENCY")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 {
			return Config{}, fmt.Errorf("UNIVERSE_ALERT_CONCURRENCY must be a positive integer")
		}
		cfg.UniverseAlertConcurrency = n
	}

	return cfg, nil
}

// DefaultTicker returns the MVP default symbol for empty requests.
func DefaultTicker() string { return defaultSymbol }

// ScrapeBrowserUA returns a browser-like User-Agent for HTML scraping (Zacks, etc.).
func (c Config) ScrapeBrowserUA() string {
	if s := strings.TrimSpace(c.ScrapeUserAgent); s != "" {
		return s
	}
	if s := strings.TrimSpace(c.YahooUserAgent); s != "" {
		return s
	}
	return ""
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, err
	}
	return d, nil
}
