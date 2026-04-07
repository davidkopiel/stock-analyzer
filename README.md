# Stock Analyzer — Architecture Deep Dive

> This document is written for someone who uses and understands this application but wants to deeply understand *how* it is built — how the pieces fit together, why they were designed that way, and what each part is actually doing under the hood.

---

## Table of Contents

1. [The Big Picture — What This App Does](#1-the-big-picture)
2. [The Three Services — How the App is Deployed](#2-the-three-services)
3. [The Backend — How the Go Server is Structured](#3-the-backend)
4. [Data Sources — Where Market Data Comes From](#4-data-sources)
5. [The Caching Brain — How Redis Works Here](#5-the-caching-brain-redis)
6. [Module 1 — The Core Analysis Engine](#6-module-1-the-core-analysis-engine)
7. [The Technical Indicators — The Math Explained](#7-the-technical-indicators)
8. [Graham Intrinsic Value — The Valuation Formula](#8-graham-intrinsic-value)
9. [The News Engine — 24/7 Market Intelligence](#9-the-news-engine)
10. [The Alert System — When Telegram Messages Are Sent](#10-the-alert-system)
11. [The Screener — The Daily Stock Hunt](#11-the-screener)
12. [The Frontend — How the UI is Built](#12-the-frontend)
13. [The Startup Sequence — How Everything Comes Alive](#13-the-startup-sequence)
14. [Configuration — How the App is Tuned](#14-configuration)
15. [The Full Data Flow — A Request from Click to Screen](#15-the-full-data-flow)
16. [Key Design Decisions and Why](#16-key-design-decisions-and-why)

---

## 1. The Big Picture

This application is a **personal stock market intelligence platform**. Its goal is to help you find undervalued stocks before the crowd does, monitor the news 24 hours a day, and alert you on Telegram when a stock meets specific buy conditions.

It combines three ideas from classic investing:

- **Technical Analysis** — studying a stock's price history to find patterns (RSI, MACD, moving averages)
- **Fundamental Analysis** — looking at the actual business numbers like earnings and profit margins
- **Value Investing** — specifically Benjamin Graham's method of calculating what a stock is *really worth* (intrinsic value), and only buying when the price is significantly below that worth

The application never sleeps. Even when you are not looking at the dashboard, it is:
- Scanning news websites every minute
- Checking your watchlist stocks every 10 minutes for buy signals
- Sending you a pre-market summary every morning at 06:30 UTC
- Running a global stock screener every day at 06:00 UTC

---

## 2. The Three Services — How the App is Deployed

The application is split into three completely separate programs that run together using a tool called **Docker Compose**. Think of Docker Compose as a stage manager that starts all the actors in the right order.

```
┌─────────────────────────────────────────────────────────┐
│                     Your Computer                        │
│                                                          │
│   ┌──────────────┐   ┌──────────────┐   ┌───────────┐  │
│   │   Frontend   │   │   Go API     │   │   Redis   │  │
│   │  (React app) │──▶│  (Backend)   │──▶│ (Memory)  │  │
│   │  Port 3000   │   │  Port 8080   │   │ Port 6379 │  │
│   └──────────────┘   └──────────────┘   └───────────┘  │
│                                │                         │
│                                ▼                         │
│                    External Internet                     │
│              (Yahoo Finance, FMP, News sites)            │
└─────────────────────────────────────────────────────────┘
```

### Service 1: Redis (The Memory)

**Redis** is a database that lives entirely in your computer's RAM (memory), making it extremely fast. It is not like a traditional database with tables and rows — it is more like a giant dictionary where you store a piece of data with a name (called a "key") and retrieve it later by that name.

This application uses Redis as three things simultaneously:
1. **A cache** — storing data downloaded from Yahoo Finance so we don't have to download it again 10 seconds later
2. **Permanent storage** — your watchlist and portfolio symbols are saved here and survive restarts
3. **A message bus** — the news feed is stored here so multiple parts of the backend can read from it

Redis runs as an official Docker image (`redis:7-alpine` — the "alpine" means a tiny, minimal version of Linux).

### Service 2: The Go API (The Brain)

This is the main program, written in the **Go programming language**. It does everything:
- Fetches data from external sources (Yahoo Finance, FMP)
- Runs all the analysis (RSI, MACD, Graham)
- Monitors the news
- Sends Telegram messages
- Serves API responses to the frontend

It is compiled into a single binary file (a program with no dependencies) that runs in a Docker container. The Dockerfile uses a **multi-stage build** — the first stage compiles the code, the second stage creates a tiny container with just the compiled program, making the final image very small.

### Service 3: The Frontend (The Face)

The user interface is a **React** application (written in TypeScript). When you open `localhost:3000` in your browser, Nginx (a web server) serves the HTML, CSS, and JavaScript files. Your browser then runs this JavaScript code, which draws the dashboard, talks to the Go API, and displays the data.

The frontend is also compiled before running — a build tool called **Vite** bundles all the TypeScript code into optimized JavaScript files that any browser can understand.

---

## 3. The Backend — How the Go Server is Structured

The Go backend is organized using a concept called **layered architecture**. Imagine the code as floors of a building — each floor only talks to the floor directly below it, never skipping floors.

```
┌─────────────────────────────────────────────────┐
│            HTTP Layer (httpapi/)                │  ← Talks to the browser
│   Routes, request parsing, response encoding    │
├─────────────────────────────────────────────────┤
│          Service Layer (technicals/)            │  ← The business logic
│   Analysis, calculations, orchestration         │
├─────────────────────────────────────────────────┤
│           Cache Layer (cache/)                  │  ← Speed and memory
│   Redis reads/writes, TTL management            │
├─────────────────────────────────────────────────┤
│          Data Layer (market/)                   │  ← The outside world
│   Yahoo Finance, FMP API, Zacks scraper         │
└─────────────────────────────────────────────────┘
```

### The Entry Point: `cmd/api/main.go`

Every program has to start somewhere. In Go, that place is always the `main()` function in `cmd/api/main.go`. This file is the **wiring diagram** of the entire application — it creates every component and connects them together.

Here is what `main()` does, step by step:

1. **Loads configuration** — reads environment variables from the `.env` file
2. **Creates a logger** — so all parts of the app can write structured log messages
3. **Connects to Redis** — and immediately tests the connection with a "ping"
4. **Creates all the clients** — the Yahoo Finance client, the FMP API client
5. **Creates the analysis service** — the brain that runs all the calculations
6. **Creates the news engine** — the 24/7 news monitoring daemon
7. **Creates the Telegram notifier** — the alert delivery system
8. **Creates the screener service** — the daily global stock hunt
9. **Creates the HTTP server** — to handle requests from the browser
10. **Starts all background workers** — in separate goroutines (explained below)
11. **Waits for a shutdown signal** — then gracefully stops everything

### Goroutines — Go's Secret Superpower

In most programming languages, if you want to do multiple things at the same time, it's complicated and expensive. Go has a built-in concept called **goroutines** — lightweight threads that are extremely cheap to create.

The line `go aw.Run(workerCtx)` means: "start this function running in the background right now, don't wait for it to finish, and continue to the next line." This is how the app runs the news engine, alert worker, and market pulse worker all at the same time as serving HTTP requests — they're all goroutines running concurrently.

### Context — The Shutdown Signal

Every function that does network calls or could run for a long time accepts a `context.Context` parameter. A context is like a remote control that lets you cancel an operation. When the user presses Ctrl+C to stop the server, a cancellation signal flows through all contexts, causing every goroutine to gracefully stop what it's doing.

---

## 4. Data Sources — Where Market Data Comes From

The application pulls data from three external sources, all free-tier:

### Yahoo Finance (via `internal/market/yahoo/`)

Yahoo Finance is used for **chart data** — the historical daily closing prices that are needed to calculate RSI, MACD, and moving averages.

The Go code doesn't use an official Yahoo Finance API (there isn't one). Instead, it calls the same URL that Yahoo's own website uses internally, using a technique called **web scraping**. It sends an HTTP request pretending to be a browser (using a `User-Agent` header that looks like Chrome), downloads JSON data, and parses it.

Two types of requests are made:
- **Quote chart**: `6 months of daily closing prices` — used for technical analysis
- **Price chart**: `1 month of daily prices` — used for the candlestick chart in the UI

### Financial Modeling Prep / FMP (via `internal/market/fmp/`)

FMP is a financial data API that provides **fundamental data** — the business numbers like:
- **EPS (Earnings Per Share)** — how much profit the company made per share last year
- **P/E Ratio** — the price-to-earnings ratio (how expensive the stock is relative to earnings)
- **Market Cap** — the total value of all the company's shares

This data is required for Graham's intrinsic value calculation. Without it, the Graham IV section shows "unavailable."

FMP also provides **symbol search** — when you type "APPL" in the search bar, FMP's API returns a list of matching company symbols and names.

The free tier of FMP allows roughly 250 API calls per day. The application caches responses aggressively to stay within this limit.

### Zacks (via `internal/market/zacks/`)

Zacks is a financial analysis website. The application can scrape data from their public pages when needed. This is less used than Yahoo or FMP in the current implementation.

---

## 5. The Caching Brain — Redis

Caching is one of the most important concepts in this application. Without it, every time you look at a stock, the app would have to download fresh data from Yahoo Finance — which is slow (takes ~1-2 seconds) and could get your IP address blocked for making too many requests.

### How the Cache Works

The cache is simple: before fetching data from the internet, always check Redis first. If the data is there and not expired, use it. If not, fetch it, store it, and return it.

```
Request for AAPL data
         │
         ▼
  Check Redis: does key
  "module1:chart:AAPL:6mo:1d" exist?
         │
    ┌────┴────┐
   YES       NO
    │         │
    │         ▼
    │    Fetch from Yahoo Finance
    │         │
    │         ▼
    │    Store in Redis with 10-minute timer
    │         │
    └────┬────┘
         │
         ▼
   Return data to user
```

### Redis Keys Used in This App

Every piece of data stored in Redis has a unique name (key). Here are the important ones:

| Key | What it stores | How long it lasts |
|-----|---------------|-------------------|
| `module1:chart:AAPL:6mo:1d` | 6 months of daily prices for AAPL | 10 minutes |
| `module1:fund:v7:AAPL` | FMP fundamentals (EPS, P/E) for AAPL | 10 minutes |
| `app:watchlist:v1` | Your list of watchlist symbols | Forever |
| `app:portfolio:v1` | Your portfolio symbols | Forever |
| `news:feed:v1` | The latest 200 news articles | 4 hours |
| `news:seen:v1:abc123` | Record that article "abc123" was already processed | 24 hours |
| `screener:daily:v1` | Today's top stock picks | 23 hours |
| `app:alert:sent:v1:AAPL` | Record that a buy alert was already sent for AAPL | 8 hours |

### TTL — Time To Live

When you store something in Redis with a TTL (Time To Live), it automatically disappears after that duration. This is how the cache stays fresh. A quote cached for 45 seconds will be slightly stale, but for analysis purposes this is acceptable and saves many API calls.

### SetNX — The Deduplication Lock

`SetNX` means "Set if Not eXists." It is an atomic operation that tries to create a key and tells you whether it succeeded. This is used throughout the app as a deduplication mechanism:

- Before sending a Telegram buy alert for AAPL, the app tries `SetNX("app:alert:sent:v1:AAPL", 8 hours)`
- If it returns `true`, the key was created — meaning no alert was sent in the last 8 hours, so send it now
- If it returns `false`, the key already exists — meaning an alert was already sent recently, so skip it

This prevents the same alert from firing dozens of times in a row.

---

## 6. Module 1 — The Core Analysis Engine

"Module 1" is the name given to the main analysis function. When you search for a stock in the UI and click "Load", the frontend calls `GET /api/v1/analyze?symbol=AAPL`, which triggers Module 1.

### What Module 1 Does

The function `AnalyzeModule1` in `internal/technicals/service_module1.go` orchestrates everything:

```
Symbol: "AAPL"
    │
    ├── 1. Check Redis cache for chart data
    │       Hit?  → use cached prices
    │       Miss? → fetch 6 months of daily closes from Yahoo Finance
    │
    ├── 2. Check Redis cache for fundamentals
    │       Hit?  → use cached EPS, P/E
    │       Miss? → fetch from FMP API
    │
    ├── 3. Calculate Technical Indicators
    │       SMA10, SMA20, SMA50 (moving averages)
    │       RSI14 (momentum oscillator)
    │       MACD(12,26,9) (trend indicator)
    │
    ├── 4. Calculate Graham Intrinsic Value
    │       Using EPS from FMP
    │       Formula: IV = EPS × (8.5 + 2 × growthRate)
    │
    └── 5. Return the complete Module1Response
            Current price, change %, volume
            All technical indicators with signals
            Graham IV + Margin of Safety %
```

### The Module1Response — What Gets Returned

The analysis result is a structured data package sent as JSON to the frontend. It contains:

- **CurrentData**: live price, change percentage, volume, currency, timestamp
- **TechnicalIndicators**: SMA10/20/50, RSI14, MACD line/signal/histogram, crossover signal
- **ValueModels**:
  - *Fundamentals*: P/E ratio, EPS, revenue growth
  - *Graham*: intrinsic value, margin of safety %, a diagnostic note if IV couldn't be calculated

---

## 7. The Technical Indicators — The Math Explained

### SMA — Simple Moving Average (`internal/technicals/sma.go`)

A moving average smooths out daily price noise to reveal the underlying trend. The SMA10 is simply the average of the last 10 closing prices.

**Example**: If AAPL closed at 180, 182, 178, 185, 183, 181, 179, 184, 186, 188 over the last 10 days, SMA10 = (180+182+178+185+183+181+179+184+186+188) / 10 = **182.6**

The app calculates three SMAs:
- **SMA10** — short-term trend (last 2 weeks)
- **SMA20** — medium-term trend (last month)
- **SMA50** — long-term trend (last 2.5 months)

When the current price is above the SMA50, the stock is in a long-term uptrend. When price crosses above the SMA20, that's a bullish signal.

### RSI — Relative Strength Index (`internal/technicals/rsi.go`)

RSI measures momentum — not whether the price is high or low in absolute terms, but whether it has been moving up or down *aggressively* recently. It always produces a number between 0 and 100.

The RSI formula uses **Wilder's Smoothing Method**:
1. For each day, calculate the price change vs the previous day
2. Separate changes into "gains" (price went up) and "losses" (price went down)
3. Calculate the average gain and average loss over 14 days
4. RSI = 100 - (100 / (1 + average_gain / average_loss))

**Interpretation**:
- RSI **above 70**: Overbought — the stock has risen too fast, may be due for a pullback
- RSI **below 30**: Oversold — the stock has fallen sharply, may be ready to recover
- RSI **below 35**: This app's alert threshold — buy signals require RSI < 35

The key insight is that RSI is *relative* — a stock at $200 with RSI 25 is more interesting than a stock at $50 with RSI 65.

### MACD — Moving Average Convergence Divergence (`internal/technicals/macd.go`)

MACD is a trend-following indicator that shows the relationship between two moving averages. The standard settings are MACD(12, 26, 9):

1. Calculate **EMA12** — Exponential Moving Average over 12 days
2. Calculate **EMA26** — Exponential Moving Average over 26 days
3. **MACD Line** = EMA12 - EMA26 (positive = short-term momentum above long-term)
4. **Signal Line** = 9-day EMA of the MACD Line (a smoothed version)
5. **Histogram** = MACD Line - Signal Line (shows acceleration/deceleration)

**EMA vs SMA**: Unlike SMA which weights all days equally, an Exponential Moving Average gives more weight to recent prices. EMA12 reacts faster to price changes than EMA26.

**Crossover signals** (the most important part):
- **Bullish Cross**: When MACD crosses *above* the Signal Line — historically a buy signal
- **Bearish Cross**: When MACD crosses *below* the Signal Line — historically a sell signal
- **Bullish Bias**: MACD is above the Signal Line (upward momentum)
- **Bearish Bias**: MACD is below the Signal Line (downward momentum)

The app needs at least 50 data points to calculate MACD reliably, because the slow EMA needs time to warm up before producing meaningful values.

---

## 8. Graham Intrinsic Value — The Valuation Formula

Benjamin Graham was Warren Buffett's mentor and the father of value investing. His core idea: every stock has a true, calculable *intrinsic value* based on the company's earnings, and you should only buy when the market price is significantly below that value.

### The Formula (`internal/technicals/graham.go`)

```
Intrinsic Value = EPS × (8.5 + 2 × growthRate)
```

Where:
- **EPS** (Earnings Per Share) = the company's annual profit divided by number of shares
- **8.5** = Graham's baseline P/E ratio for a company with zero growth
- **growthRate** = expected annual earnings growth rate in percent (default: 5%)

**Example with AAPL**:
- EPS = $6.57
- Growth rate = 5%
- IV = 6.57 × (8.5 + 2×5) = 6.57 × 18.5 = **$121.55**

If AAPL is trading at $180, it is *above* Graham's intrinsic value — the market is pricing in more growth than Graham's formula assumes. If it's trading at $90, it's at a deep discount.

### Margin of Safety

Margin of Safety is the percentage discount between the current price and the intrinsic value:

```
Margin of Safety % = (Intrinsic Value - Current Price) / Intrinsic Value × 100
```

A positive margin of safety means the stock is trading below its calculated fair value. Graham recommended buying only when the margin of safety is at least 33% — meaning the stock is at least 33% cheaper than its intrinsic value.

This app uses a 15% margin of safety as the buy alert threshold (price must be below IV × 0.85).

### Why Graham IV Sometimes Shows "Unavailable"

The formula requires a positive EPS (the company must be profitable). If:
- The FMP API key is not set
- The company reported a loss last year (negative EPS)
- FMP's free tier doesn't include EPS for this particular symbol

...then Graham IV cannot be calculated, and the field shows "unavailable" with a diagnostic message explaining why.

---

## 9. The News Engine — 24/7 Market Intelligence

The news engine (`internal/news/engine.go`) is a background daemon that never stops running. It is one of the most architecturally interesting parts of this application.

### How the Polling Loop Works

```
Every 60 seconds:
    │
    ├── Launch 4 goroutines simultaneously:
    │       ├── Fetch headlines from Maya (Israeli news)
    │       ├── Fetch headlines from BizPortal (Israeli financial news)
    │       ├── Fetch latest SEC filings from EDGAR (US company disclosures)
    │       └── Fetch Yahoo Finance news for your watchlist symbols
    │
    ├── Wait for all 4 to finish
    │
    ├── For each new article:
    │       ├── Try SetNX("news:seen:v1:{articleID}", 24 hours)
    │       ├── If key already existed: SKIP (already processed)
    │       └── If key was new:
    │               ├── Analyze sentiment (positive / negative / neutral)
    │               ├── Check if article has "trigger keywords" (earnings, upgrade, etc.)
    │               ├── Mark as HIGH PRIORITY if: positive sentiment + stock is undervalued
    │               └── Add to "novel" list
    │
    ├── For each novel article with positive sentiment + keywords:
    │       └── Fire alert callback → sends Telegram message
    │
    └── Merge novel articles into the Redis feed (newest first, max 200)
```

### The 4 News Sources

Each source has its own adapter file in `internal/news/`:

- **Maya** (`maya.go`): Scrapes maya.tase.co.il — the Tel Aviv Stock Exchange's official disclosure platform. All Israeli public companies must file announcements here.
- **BizPortal** (`bizportal.go`): A major Israeli financial news website, similar to MarketWatch for Israeli stocks.
- **EDGAR** (`edgar.go`): The US SEC's (Securities and Exchange Commission) electronic filing system. When a US company releases quarterly earnings, files an 8-K (material event), or makes any major disclosure, it appears here. This is the most authoritative source for US company news.
- **Yahoo Finance News** (`yahoo_news.go`): Yahoo's news aggregator, filtered to your watchlist symbols when possible.

### Sentiment Analysis (`internal/news/sentiment.go`)

Sentiment is determined by scanning the headline for keyword lists:

**Positive keywords**: earnings beat, revenue growth, upgrade, partnership, expansion, record profit, raised guidance...

**Negative keywords**: earnings miss, revenue decline, downgrade, bankruptcy, layoffs, investigation, recall...

**Trigger keywords**: specific words that indicate something *actionable* is happening — things like "buy rating," "strong buy," "earnings surprise," "breakout," "undervalued."

If a headline contains trigger keywords AND has positive sentiment AND the stock is currently undervalued (price below Graham IV), it gets flagged as **HIGH PRIORITY** and the Telegram message is prefixed with "🔥 HIGH PRIORITY BUY."

### Deduplication — Why You Don't Get the Same Article 50 Times

Without deduplication, every poll cycle (every minute) would re-process the same articles. The engine avoids this with a two-level dedup:

1. **Redis SetNX on article ID**: Before processing any article, a 24-hour key is set. If it already exists, skip. This prevents the same article from being processed again.
2. **In-memory dedup within the feed**: When merging new articles into the stored feed, a second pass removes any duplicates by ID.

### The Callback Architecture

The news engine doesn't know about Telegram. It doesn't import the Telegram code. Instead, when it finds a trigger article, it calls an `AlertCallback` function that was passed in from outside (in `main.go`).

This is a **dependency inversion** design pattern: the engine says "call this function when something important happens" without caring what that function does. The function that gets wired in happens to send a Telegram message, but it could be anything — email, SMS, a webhook, etc.

---

## 10. The Alert System — When Telegram Messages Are Sent

There are four distinct types of Telegram messages this app can send:

### Type 1: Buy Signal Alert (Watchlist Worker)

**File**: `internal/worker/alerts.go`  
**Schedule**: Checks every 10 minutes  
**Conditions** (ALL must be true):
1. RSI14 is below 35 (stock is oversold)
2. Current price is below Graham IV × 0.85 (stock is at least 15% below intrinsic value)
3. Graham IV could be calculated (requires positive EPS from FMP)
4. No alert was sent for this symbol in the last 8 hours

**Message format**:
```
Buy signal (Module 3)
AAPL
Price 145.00 < Graham IV×0.85 (162.50)
RSI14=32.50 (<35)
IV=191.18
```

### Type 2: News Alert (Market Pulse Worker)

**File**: `internal/worker/market_pulse.go`  
**Schedule**: Real-time (fired by news engine)  
**Conditions**: New article with positive sentiment + trigger keywords  
**Message format**:
```
📰 Market Pulse Alert
🔥 HIGH PRIORITY BUY
[AAPL] Apple Reports Record Quarter, Raises Guidance
Source: yahoo
Keywords: earnings beat, raised guidance
https://...
```

### Type 3: Pre-Market Summary

**Schedule**: Daily at 06:30 UTC (09:30 Israel time, 01:30 US Eastern)  
**Content**: Top 5 picks from the daily screener, with P/E, operating margin, and margin of safety

### Type 4: Post-Market Summary

**Schedule**: Daily at 17:00 UTC (20:00 Israel time, 12:00 US Eastern)  
**Content**: Performance summary of all portfolio stocks — price, change %, RSI, margin of safety

### Dedup TTL — Why Alerts Don't Spam

Each alert type uses Redis `SetNX` to prevent repeated sending:
- Buy signal alerts: 8-hour dedup (one alert per stock per 8 hours)
- News alerts: 4-hour dedup per article ID
- Pre/post-market: 20-hour dedup per day

---

## 11. The Screener — The Daily Stock Hunt

The screener (`internal/screener/screener.go`) is a systematic search across a universe of 65 pre-selected stocks looking for the best opportunities according to the "Council of Sages" criteria (a reference to combining Graham and Buffett investing principles).

### The Ticker Universe

65 stocks are hardcoded across three exchanges:

- **NYSE (35 stocks)**: Large cap financials (JPM, BAC, GS), healthcare (JNJ, PFE), energy (XOM, CVX), consumer (WMT, HD), industrials (GE, CAT), and staples (KO, PEP)
- **NASDAQ (25 stocks)**: Big tech (AAPL, MSFT, GOOGL, AMZN, META), semiconductors (NVDA, AMD), software (ADBE, CRM), biotech (BIIB, GILD)
- **TLV (15 stocks)**: Major Israeli companies (NICE, CHKP, TEVA, FROG, MNDY, WIX)

### The Filtering Process

For each of the 65 stocks, the screener:

1. Runs a full Module 1 analysis (same analysis as when you type a stock in the UI)
2. Applies filters — a stock passes only if **at least one** is true:
   - P/E ratio is available AND is reasonable (below the configured max)
   - Graham intrinsic value is positive AND price is below it (positive margin of safety)
3. Calculates a **Council Score** (0-100) for each passing stock

### The Council Score Formula

The score combines three components:

| Component | Max Points | Formula |
|-----------|-----------|---------|
| Margin of Safety | 60 pts | Direct: a 50% MOS gives 50 points |
| P/E Ratio | 25 pts | (1 - PE/MaxPE) × 25 — lower P/E = more points |
| Deep Discount Bonus | 15 pts | Added if price is below 70% of intrinsic value |

The top 5 scoring stocks are saved to Redis as `screener:daily:v1` and displayed in the Daily Picks tab.

### Why the Screener Runs at 06:00 UTC

06:00 UTC is before the US market opens (US Eastern time is UTC-4 or UTC-5). By running the screener before the market opens, you get the daily picks ready before trading begins, which is when the pre-market summary (06:30 UTC) is sent to Telegram.

On startup, the screener also runs automatically after a 10-second delay — this is why the Daily Picks tab populates a few minutes after you start the application.

### Concurrency — Scanning 65 Stocks Quickly

Scanning 65 stocks one at a time would take too long (each requires 2 network calls). The screener uses a **semaphore** with 5 concurrent workers — meaning it runs 5 stocks simultaneously, cycling through all 65 in batches of 5.

A small stagger (120ms between starts) is added to avoid hitting Yahoo Finance's rate limits with a burst of simultaneous requests.

---

## 12. The Frontend — How the UI is Built

The frontend (`frontend/src/`) is a **React** application written in **TypeScript**. React is a JavaScript library developed by Facebook for building interactive user interfaces.

### Key Concepts

**TypeScript** is JavaScript with type safety — it forces you to declare what kind of data each variable holds. This catches many bugs at compile time rather than at runtime.

**React Components** are the building blocks of the UI. Each component is a function that returns what should be displayed on screen. The whole dashboard is built by nesting components inside each other.

**React Hooks** are special functions that let components remember state and react to changes:
- `useState` — stores a value that, when changed, causes the component to re-render
- `useEffect` — runs code when the component appears on screen (used to fetch data)
- `useCallback` — creates a function that doesn't change on every render
- `useMemo` — calculates a value only when its dependencies change (used for performance)

### The Component Tree

```
Dashboard (the whole page)
├── WatchlistSidebar (left panel — your watchlist)
├── Top bar (connection status, trading sessions clock, UTC time)
├── Header (symbol search + Load button)
└── Tab panels:
    ├── Analysis Tab
    │   ├── Price info card (symbol, price, change, volume)
    │   ├── PriceChart (candlestick chart using TradingView library)
    │   ├── TechnicalCore (SMA, RSI, MACD display)
    │   └── ValueModels (P/E, EPS, Graham IV, Margin of Safety)
    ├── Market Pulse Tab
    │   └── MarketPulseFeed (scrollable news feed)
    └── Daily Picks Tab
        └── DailyRecommendations (top 5 screener results)
```

### The API Client Layer (`frontend/src/api/`)

The frontend never directly imports the backend code. Instead, it communicates through HTTP — the same protocol your browser uses to load websites. Each backend endpoint has a corresponding TypeScript function:

- `fetchAnalyze(symbol)` → calls `GET /api/v1/analyze?symbol=AAPL`
- `fetchWatchlist()` → calls `GET /api/v1/watchlist`
- `postWatchlist(symbol, action)` → calls `POST /api/v1/watchlist`
- `fetchDailyScreener()` → calls `GET /api/v1/screener/daily`

### The Price Chart

The chart uses **lightweight-charts** from TradingView — the same library used on TradingView's own website. It renders a candlestick chart inside an HTML `<canvas>` element (a raw drawing surface).

**Important limitation**: The OHLC data (Open, High, Low, Close) for each candle is currently **synthetic** — it's generated mathematically from the single closing price that Yahoo Finance provides. Real candlestick data requires a premium data source. The chart shows the right price and general trend, but the individual candle shapes are approximations.

### Vite — The Build System

**Vite** is the tool that compiles the TypeScript + JSX (React's HTML-in-JavaScript syntax) into plain JavaScript that browsers can understand. In development mode, Vite has a hot-reload server — every time you save a file, the browser instantly updates without a full refresh. For production, it bundles and minifies everything into a few optimized files.

### Tailwind CSS — The Styling System

**Tailwind** is a CSS framework where instead of writing separate CSS files, you add utility class names directly to HTML elements:

```html
<div class="rounded-xl border border-slate-800/90 bg-terminal-panel/80 p-4">
```

Each class name applies exactly one CSS rule. This keeps styles co-located with the component and makes it easy to build a consistent dark terminal aesthetic throughout the app.

---

## 13. The Startup Sequence — How Everything Comes Alive

Here is the exact order of events when you run `docker compose up`:

```
T+0s    Docker starts Redis container
T+1s    Docker starts Go API container
         ├── Config loaded from environment variables
         ├── Logger created (JSON format to stdout)
         ├── Redis connection established + pinged
         ├── Yahoo Finance client created
         ├── FMP API client created
         ├── Technicals service created (wraps all clients + cache)
         ├── Watchlist store created
         ├── Screener service created
         ├── Market Pulse worker created
         ├── News engine created (with alert callback wired to Telegram)
         ├── HTTP server created (all routes registered)
         ├── Alert worker started (goroutine)
         ├── News engine started (goroutine) → immediately polls all 4 news sources
         ├── Market Pulse worker started (goroutine)
         └── HTTP server starts listening on :8080
T+10s   Screener auto-runs in background (goroutine)
         └── Scans 65 stocks, ~2 minutes to complete
T+12s   Docker starts Frontend container
         └── Nginx begins serving the React app on port 3000
T+~2min Screener finishes, results stored in Redis
         └── Daily Picks tab now shows data
```

---

## 14. Configuration — How the App is Tuned

The application follows the **12-factor app** methodology — all configuration comes from environment variables. This means you can change behavior without modifying code, just by changing values in the `.env` file.

### The `.env` File

Create this file at the project root. It is gitignored (never committed to version control) because it contains secret keys.

```env
# Required for Graham IV, symbol search, and the screener
FMP_API_KEY=your_key_here

# Required for Telegram alerts (both must be set)
TELEGRAM_BOT_TOKEN=123456789:ABCdef...
TELEGRAM_CHAT_ID=987654321
```

### Important Config Values (with defaults)

| Variable | Default | What it controls |
|----------|---------|-----------------|
| `QUOTE_CACHE_TTL` | 45s | How long a stock quote stays cached |
| `HISTORY_CACHE_TTL` | 10m | How long price history stays cached |
| `YAHOO_ANALYZE_RANGE` | 6mo | How much history to download for analysis |
| `WATCHLIST_WORKER_INTERVAL` | 10m | How often the buy signal scanner runs |
| `WATCHLIST_WORKER_CONCURRENCY` | 4 | How many stocks scanned in parallel |
| `NEWS_POLL_INTERVAL` | 60s | How often news sources are checked |
| `SCREENER_RUN_HOUR` | 6 | UTC hour when the screener runs daily |
| `PORTFOLIO_SCAN_INTERVAL` | 30s | How often portfolio stocks are priority-scanned |

---

## 15. The Full Data Flow — A Request from Click to Screen

Let's trace exactly what happens when you open the app and load a stock:

### Step 1: Browser loads the page

You open `http://localhost:3000`. Nginx serves `index.html` and the compiled JavaScript bundle. Your browser runs the JavaScript, which renders the React Dashboard component.

### Step 2: The default stock loads

The `Dashboard` component calls `useEffect(() => { load('FROG') }, [])` — meaning "as soon as this component appears on screen, load the stock FROG." The `load` function calls `fetchAnalyze('FROG')`.

### Step 3: The HTTP request travels to the backend

`fetchAnalyze` calls `fetch('/api/v1/analyze?symbol=FROG')`. In the Docker network, this goes from your browser → Nginx (port 3000) → Go API (port 8080). Wait — actually the frontend in this setup calls the API directly on port 8080 during development (the Vite dev server proxies the request), or Nginx handles the routing in production.

### Step 4: The Go backend receives the request

The Chi router matches the URL `/api/v1/analyze` and calls `handleModule1Analyze`. This extracts `symbol=FROG` from the query string and calls `svc.AnalyzeModule1(ctx, "FROG")`.

### Step 5: Cache check

The service checks Redis for `module1:chart:FROG:6mo:1d`:
- **Cache hit**: Returns immediately with cached prices
- **Cache miss**: Calls Yahoo Finance's chart API, receives JSON with 6 months of daily closes, stores in Redis with 10-minute TTL

### Step 6: Fundamentals check

Checks Redis for `module1:fund:v7:FROG`:
- **Cache hit**: Returns cached EPS, P/E
- **Cache miss**: Calls FMP's `/stable/quote?symbol=FROG`, extracts EPS and P/E, stores in Redis

### Step 7: Calculations

With prices and fundamentals in hand:
- `RSI(closes, 14)` → calculates RSI from the slice of 180 closing prices
- `MACD(closes)` → calculates EMA12, EMA26, MACD line, signal, histogram
- `SMA(closes, 10)`, `SMA(closes, 20)`, `SMA(closes, 50)` → three moving averages
- `GrahamIntrinsicValueClassic(eps, 5.0)` → intrinsic value
- `MarginOfSafetyPct(iv, price)` → margin of safety percentage

### Step 8: Response sent to browser

The complete `Module1Response` struct is serialized to JSON and sent back. The frontend receives it, updates React state, and the components re-render: the price appears, the chart draws, the RSI gauge updates, the Graham IV card populates.

---

## 16. Key Design Decisions and Why

### Why Go for the backend?

Go compiles to a single binary with no runtime dependencies. It handles concurrency extremely well (goroutines are cheap — you can run thousands). It starts in milliseconds. Its standard library covers most needs (HTTP server, JSON, logging), reducing reliance on third-party packages.

### Why Redis instead of a traditional database like PostgreSQL?

This application reads and writes data far more than it needs complex queries. Redis operations complete in under 1 millisecond. The data model is simple (mostly key-value with TTLs). A SQL database would be overkill and slower.

### Why cache so aggressively?

The free tiers of Yahoo Finance and FMP have rate limits. Making too many requests risks getting blocked or hitting billing limits. Caching ensures the same data is reused across multiple parts of the app (the alert worker, the screener, and the UI might all need AAPL data within a few seconds).

### Why separate the news engine from the Telegram notifier?

This follows the **Single Responsibility Principle**: each component does one thing. The news engine finds and classifies news. The Telegram notifier sends messages. By keeping them separate (connected only through a callback function), you could swap out Telegram for email or Slack without changing the news engine code.

### Why a rolling feed of 200 items?

Storing the complete news history would grow indefinitely and slow down every read. 200 items covers roughly 3-4 hours of news activity. Items older than that are still preserved in the 24-hour dedup keys — they just don't appear in the live feed anymore.

### Why synthetic OHLC charts?

Yahoo Finance's free JSON endpoint returns closing prices but not full OHLC (Open, High, Low, Close) bars. Real OHLC data requires either a premium data feed or scraping a different endpoint. The synthetic generation (mathematically deriving Open/High/Low from the Close) is a pragmatic MVP choice that shows the right price trend without the extra complexity of a different data pipeline.

### Why TypeScript for the frontend?

JavaScript is dynamically typed — variables can hold any type at any time, which leads to runtime errors that are hard to debug. TypeScript adds a compile-time type checker: if the API returns `{ price: number }` but the UI code tries to display it as a string, TypeScript reports an error before the code ever runs. For a financial application where displaying wrong data could lead to bad decisions, this type safety is valuable.

---

*This README was written to serve as a complete architectural reference. Every component described here corresponds to actual code in this repository.*
