import { useCallback, useEffect, useMemo, useState } from 'react'
import { fetchAnalyze, type Module1Response } from '../api/analyze'
import { fetchWatchlist, postWatchlist, type WatchlistResponse } from '../api/watchlist'
import { postPortfolio } from '../api/portfolio'
import { DailyRecommendations } from './DailyRecommendations'
import { MarketPulseFeed } from './MarketPulseFeed'
import { PriceChart } from './PriceChart'
import { SymbolSearchBar } from './SymbolSearchBar'
import { TechnicalCore } from './TechnicalCore'
import { TradingSessionsClock } from './TradingSessionsClock'
import { ValueModels } from './ValueModels'
import { WatchlistSidebar } from './WatchlistSidebar'

const DEFAULT_SYMBOL = 'FROG'

type Tab = 'analysis' | 'pulse' | 'recommendations'

function useClock(tickMs = 1000) {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const id = window.setInterval(() => setNow(new Date()), tickMs)
    return () => window.clearInterval(id)
  }, [tickMs])
  return now
}

function formatPrice(n: number, currency: string) {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency === 'USD' || currency.length === 3 ? currency : 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(n)
}

function formatVolume(n: number) {
  if (n >= 1_000_000_000) return `${(n / 1_000_000_000).toFixed(2)}B`
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`
  return String(n)
}

const TAB_LABELS: { id: Tab; label: string }[] = [
  { id: 'analysis',        label: 'Analysis' },
  { id: 'pulse',           label: 'Market Pulse' },
  { id: 'recommendations', label: 'Daily Picks' },
]

export function Dashboard() {
  const [activeTab, setActiveTab] = useState<Tab>('analysis')
  const [searchText, setSearchText] = useState(DEFAULT_SYMBOL)
  const [active, setActive] = useState(DEFAULT_SYMBOL)
  const [analysis, setAnalysis] = useState<Module1Response | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [wl, setWl] = useState<WatchlistResponse | null>(null)
  const [wlLoading, setWlLoading] = useState(true)
  const [wlBusy, setWlBusy] = useState(false)
  const [portfolioBusy, setPortfolioBusy] = useState(false)
  const [inPortfolio, setInPortfolio] = useState(false)

  const load = useCallback(async (sym: string) => {
    setLoading(true)
    setError(null)
    try {
      const data = await fetchAnalyze(sym)
      setAnalysis(data)
    } catch (e) {
      setAnalysis(null)
      setError(e instanceof Error ? e.message : 'Request failed')
    } finally {
      setLoading(false)
    }
  }, [])

  const refreshWl = useCallback(async () => {
    setWlLoading(true)
    try {
      const data = await fetchWatchlist()
      setWl(data)
    } catch {
      setWl(null)
    } finally {
      setWlLoading(false)
    }
  }, [])

  useEffect(() => {
    load(DEFAULT_SYMBOL)
  }, [load])

  useEffect(() => {
    refreshWl()
  }, [refreshWl])

  const commitSymbol = useCallback(
    (sym: string) => {
      const s = sym.trim().toUpperCase() || DEFAULT_SYMBOL
      setSearchText(s)
      setActive(s)
      setAnalysis(null)
      load(s)
    },
    [load],
  )

  const onLoadClick = () => commitSymbol(searchText)

  const inWatchlist = (wl?.symbols ?? []).includes(active)

  const toggleWatchlist = async () => {
    setWlBusy(true)
    try {
      const data = await postWatchlist(active, inWatchlist ? 'remove' : 'add')
      setWl(data)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Watchlist update failed')
    } finally {
      setWlBusy(false)
    }
  }

  const togglePortfolio = async () => {
    setPortfolioBusy(true)
    try {
      await postPortfolio(active, inPortfolio ? 'remove' : 'add')
      setInPortfolio(v => !v)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Portfolio update failed')
    } finally {
      setPortfolioBusy(false)
    }
  }

  const cur = analysis?.current_data
  const pct = cur?.change_percent ?? 0
  const isUp = pct >= 0

  const displayChange = useMemo(() => {
    if (cur == null) return null
    const sign = cur.change_percent >= 0 ? '+' : ''
    return `${sign}${cur.change_percent.toFixed(2)}%`
  }, [cur])

  const clock = useClock()
  const utcTime = useMemo(
    () =>
      new Intl.DateTimeFormat('en-GB', {
        timeZone: 'UTC',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
      }).format(clock),
    [clock],
  )

  return (
    <div className="flex min-h-screen w-full">
      <WatchlistSidebar
        items={wl?.items ?? []}
        activeSymbol={active}
        onSelectSymbol={commitSymbol}
        loading={wlLoading}
        onRefresh={refreshWl}
      />

      <div className="flex min-h-screen min-w-0 flex-1 flex-col">
        {/* Top bar */}
        <div className="border-b border-slate-800/80 bg-black/20 px-4 py-2.5 backdrop-blur-sm sm:px-6 lg:px-8">
          <div className="mx-auto flex max-w-7xl items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <span
                className={`h-2 w-2 rounded-full ${error ? 'bg-rose-500' : loading ? 'bg-amber-400' : 'bg-emerald-400'} shadow-[0_0_12px_currentColor]`}
                aria-hidden
              />
              <span className="font-mono text-[11px] uppercase tracking-wider text-slate-500">
                {error ? 'Feed error' : loading ? 'Syncing' : 'API connected'}
              </span>
            </div>
            {/* Trading sessions */}
            <TradingSessionsClock now={clock} />
            <div className="font-mono text-[11px] tabular-nums text-slate-500">
              UTC <span className="text-slate-400">{utcTime}</span>
            </div>
          </div>
        </div>

        <div className="mx-auto flex w-full max-w-7xl flex-1 flex-col px-4 pb-10 pt-0 sm:px-6 lg:px-8">
          {/* Header */}
          <header className="mb-6 flex flex-col gap-6 border-b border-slate-800/80 pb-6 pt-4 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <p className="font-mono text-[10px] font-medium uppercase tracking-[0.28em] text-emerald-400/80">
                Market Pulse · Module 1 · Watchlist · Module 3 alerts
              </p>
              <h1 className="mt-1.5 text-2xl font-semibold tracking-tight text-white sm:text-3xl">Stock Terminal</h1>
              <p className="mt-1 max-w-lg text-sm leading-relaxed text-slate-400">
                24/7 news monitoring, global screener, RSI / MACD / Graham IV, Telegram alerts.
              </p>
            </div>
            <div className="flex w-full max-w-2xl flex-col gap-2 sm:flex-row sm:items-start">
              <SymbolSearchBar
                value={searchText}
                onChange={setSearchText}
                onSelectSymbol={commitSymbol}
                disabled={loading}
              />
              <button
                type="button"
                onClick={onLoadClick}
                disabled={loading}
                className="h-11 shrink-0 rounded-lg bg-emerald-500 px-5 text-sm font-semibold text-slate-950 shadow-glow transition hover:bg-emerald-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-400 disabled:opacity-50"
              >
                Load
              </button>
            </div>
          </header>

          {error && (
            <div
              role="alert"
              className="mb-6 rounded-lg border border-rose-500/40 bg-rose-950/40 px-4 py-3 text-sm text-rose-200"
            >
              {error}
            </div>
          )}

          {/* Tab bar */}
          <div className="mb-6 flex gap-1 rounded-lg border border-slate-800/80 bg-black/20 p-1 w-fit">
            {TAB_LABELS.map(t => (
              <button
                key={t.id}
                type="button"
                onClick={() => setActiveTab(t.id)}
                className={`rounded-md px-4 py-1.5 font-mono text-xs font-semibold uppercase tracking-wide transition ${
                  activeTab === t.id
                    ? 'bg-emerald-500/20 text-emerald-300 ring-1 ring-emerald-500/40'
                    : 'text-slate-500 hover:text-slate-300'
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>

          {/* ── TAB: Analysis ── */}
          {activeTab === 'analysis' && (
            <div className="grid flex-1 gap-6 lg:grid-cols-12">
              <section className="lg:col-span-4">
                <div className="rounded-2xl border border-slate-800/90 bg-terminal-panel/90 p-6 shadow-xl shadow-black/40 ring-1 ring-white/5 backdrop-blur-sm">
                  <div className="flex items-start justify-between gap-4">
                    <div>
                      <p className="font-mono text-xs uppercase tracking-wider text-slate-500">Symbol</p>
                      <p className="mt-1 font-mono text-2xl font-semibold text-white">{active}</p>
                    </div>
                    <div className="flex shrink-0 flex-col items-end gap-2">
                      {analysis?.cached && (
                        <span className="rounded-md border border-slate-600/80 bg-slate-800/60 px-2 py-1 font-mono text-[10px] uppercase tracking-wide text-slate-400">
                          Cached
                        </span>
                      )}
                      <button
                        type="button"
                        onClick={toggleWatchlist}
                        disabled={wlBusy || !active}
                        className={`rounded-md border px-3 py-1.5 font-mono text-[10px] font-semibold uppercase tracking-wide transition disabled:opacity-40 ${
                          inWatchlist
                            ? 'border-rose-500/40 bg-rose-950/30 text-rose-200 hover:bg-rose-950/50'
                            : 'border-emerald-500/40 bg-emerald-950/30 text-emerald-200 hover:bg-emerald-950/50'
                        }`}
                      >
                        {wlBusy ? '…' : inWatchlist ? 'Remove' : 'Add'} watchlist
                      </button>
                      <button
                        type="button"
                        onClick={togglePortfolio}
                        disabled={portfolioBusy || !active}
                        className={`rounded-md border px-3 py-1.5 font-mono text-[10px] font-semibold uppercase tracking-wide transition disabled:opacity-40 ${
                          inPortfolio
                            ? 'border-amber-500/40 bg-amber-950/30 text-amber-200 hover:bg-amber-950/50'
                            : 'border-slate-600/40 bg-slate-800/30 text-slate-400 hover:bg-slate-800/60'
                        }`}
                      >
                        {portfolioBusy ? '…' : inPortfolio ? 'In Portfolio' : 'Add Portfolio'}
                      </button>
                    </div>
                  </div>

                  <div className="mt-8">
                    <p className="text-sm text-slate-400">Last price</p>
                    {loading && !cur ? (
                      <div className="mt-2 h-10 w-48 animate-pulse rounded bg-slate-800/80" />
                    ) : cur ? (
                      <p className="mt-2 font-mono text-4xl font-semibold tracking-tight text-white sm:text-5xl">
                        {formatPrice(cur.price, cur.currency)}
                      </p>
                    ) : (
                      <p className="mt-2 text-slate-500">—</p>
                    )}
                  </div>

                  <div className="mt-6 grid grid-cols-2 gap-4 border-t border-slate-800/90 pt-6">
                    <div>
                      <p className="text-xs uppercase tracking-wide text-slate-500">Currency</p>
                      <p className="mt-1 font-mono text-lg text-slate-200">{cur?.currency ?? '—'}</p>
                    </div>
                    <div>
                      <p className="text-xs uppercase tracking-wide text-slate-500">Day change</p>
                      {loading && !cur ? (
                        <div className="mt-2 h-7 w-24 animate-pulse rounded bg-slate-800/80" />
                      ) : cur ? (
                        <p className={`mt-1 font-mono text-lg font-semibold ${isUp ? 'text-emerald-400' : 'text-rose-400'}`}>
                          {displayChange}
                        </p>
                      ) : (
                        <p className="mt-1 text-slate-500">—</p>
                      )}
                    </div>
                    <div className="col-span-2">
                      <p className="text-xs uppercase tracking-wide text-slate-500">Volume</p>
                      <p className="mt-1 font-mono text-lg text-slate-200">{cur ? formatVolume(cur.volume) : '—'}</p>
                    </div>
                    {cur?.as_of && (
                      <div className="col-span-2">
                        <p className="text-xs uppercase tracking-wide text-slate-500">As of</p>
                        <p className="mt-1 font-mono text-sm text-slate-400">{cur.as_of}</p>
                      </div>
                    )}
                    {cur && (
                      <div className="col-span-2">
                        <p className="text-xs uppercase tracking-wide text-slate-500">History</p>
                        <p className="mt-1 font-mono text-sm text-slate-400">
                          {cur.history_bars} bars · {cur.history_range} / {cur.history_interval}
                        </p>
                      </div>
                    )}
                  </div>
                </div>
                <p className="mt-4 text-center text-xs text-slate-600">
                  Chart uses synthetic OHLC seeded from the live quote for display (MVP).
                </p>
              </section>

              <section className="flex flex-col gap-6 lg:col-span-8">
                <div className="rounded-2xl border border-slate-800/90 bg-terminal-panel/60 p-4 shadow-xl ring-1 ring-white/5 backdrop-blur-sm sm:p-5">
                  <div className="mb-4 flex items-center justify-between gap-3">
                    <div>
                      <h2 className="text-sm font-semibold text-white">Price action</h2>
                      <p className="text-xs text-slate-500">Candlestick · daily (mock path from quote)</p>
                    </div>
                    <div className="hidden font-mono text-xs text-slate-500 sm:block">TradingView lightweight-charts</div>
                  </div>
                  {loading && !cur ? (
                    <div className="flex h-[400px] flex-col items-center justify-center gap-3 rounded-lg border border-slate-800/80 bg-[#0b1220] px-4 text-center">
                      <p className="text-sm text-slate-400">Loading market data…</p>
                    </div>
                  ) : (
                    <PriceChart symbol={active} lastPrice={cur?.price ?? null} height={400} />
                  )}
                </div>

                {analysis && !loading && (
                  <div className="grid gap-6 lg:grid-cols-2">
                    <TechnicalCore
                      tech={analysis.technical_indicators}
                      currency={analysis.current_data.currency}
                      price={analysis.current_data.price}
                    />
                    <ValueModels
                      fundamentals={analysis.value_models.fundamentals}
                      graham={analysis.value_models.graham}
                      currentPrice={analysis.current_data.price}
                      currency={analysis.current_data.currency}
                    />
                  </div>
                )}
              </section>
            </div>
          )}

          {/* ── TAB: Market Pulse ── */}
          {activeTab === 'pulse' && (
            <div className="max-w-4xl">
              <MarketPulseFeed filterSymbol={active !== DEFAULT_SYMBOL ? active : undefined} />
            </div>
          )}

          {/* ── TAB: Daily Picks ── */}
          {activeTab === 'recommendations' && (
            <div className="max-w-3xl">
              <DailyRecommendations />
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
