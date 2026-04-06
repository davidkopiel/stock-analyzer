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
