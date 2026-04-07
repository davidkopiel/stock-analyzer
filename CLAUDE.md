# Stock Analyzer - Project Context

## What This Is
A 24/7 stock market monitoring and analysis platform combining technical analysis, Graham intrinsic value modeling, news monitoring, and Telegram alerts. Targets NYSE, NASDAQ, and TLV (Tel Aviv) exchanges.

## Tech Stack
- **Backend**: Go 1.23, chi/v5 router, Redis (go-redis/v9), Yahoo Finance + FMP + Zacks as data sources
- **Frontend**: React 19 + TypeScript, Vite, Tailwind CSS, lightweight-charts (TradingView)
- **Infra**: Docker Compose (Redis 7-alpine, Go API, Nginx/React frontend)

## Key Files
- `cmd/api/main.go` — entry point, wires all services
- `internal/technicals/service_module1.go` — core analysis orchestrator (Module1)
- `internal/news/engine.go` — 24/7 news poller (Maya, BizPortal, EDGAR, FMP, Yahoo)
- `internal/worker/market_pulse.go` — scheduled workers (pre/post-market, screener)
- `internal/screener/screener.go` — daily global screener ("Council of Sages" filters)
- `internal/notifiers/telegram.go` — Telegram Bot alerts
- `frontend/src/api/` — TypeScript API clients mirroring all backend routes
- `frontend/src/components/` — Dashboard, MarketPulseFeed, TechnicalCore, etc.

## HTTP API Routes
```
GET  /healthz
GET  /api/v1/quote
GET  /api/v1/analyze        # Module1: full analysis (technicals + Graham)
GET  /api/v1/search         # Symbol autocomplete (FMP)
GET  /api/v1/watchlist
POST /api/v1/watchlist      # add/remove
GET  /api/v1/news           # News feed with filters
GET  /api/v1/screener/daily # Top 5 ranked picks
GET  /api/v1/portfolio
POST /api/v1/portfolio      # add/remove
```

## Architecture Patterns
- **Layered**: service (technicals) → cache (Redis) → data clients (market/) → HTTP (httpapi/)
- **Redis-first**: quotes (45s TTL), history (10m), news feed (200 items rolling), watchlist/portfolio (persistent)
- **12-factor config**: all config via env vars (see `.env.example`)
- **Context threading**: all network/async ops accept `context.Context`
- **Structured logging**: `slog` JSON

## Redis Key Patterns
- `quote:v1:{SYMBOL}`, `history:v1:{SYMBOL}:{RANGE}:{INTERVAL}`
- `app:watchlist:v1`, `news:feed:v1`, `screener:daily:v1`

## Known Limitations / In-Progress
- Chart OHLC data is **synthetic** (seeded from live quote) — MVP placeholder
- News sentiment is basic keyword matching (no NLP)
- FMP free tier ~10 req/min — no rate-limiting logic yet
- Minimal test coverage (only RSI/SMA/MACD have unit tests)

## Running Locally
```bash
docker compose up --build
```
Requires `.env` with: `FMP_API_KEY`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`

## Default Config
- Default symbol: `FROG` (Israeli biotech)
- SMA period: 10 (env: `SMA_PERIOD`)
- Market schedule (UTC): pre-market 06:30, screener 06:00, post-market 17:00
- Exchanges: NYSE, NASDAQ, TLV
