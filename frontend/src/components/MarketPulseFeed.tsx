import { useCallback, useEffect, useRef, useState } from 'react'
import { fetchNewsFeed, type NewsItem } from '../api/news'

const POLL_MS = 30_000

function SentimentIcon({ sentiment, highPriority }: { sentiment: NewsItem['sentiment']; highPriority: boolean }) {
  if (highPriority) return <span title="High Priority Buy" className="text-base leading-none">🔥</span>
  if (sentiment === 'positive') return <span title="Positive" className="inline-block h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.6)]" />
  if (sentiment === 'negative') return <span title="Negative" className="inline-block h-2 w-2 rounded-full bg-rose-500" />
  return <span title="Neutral" className="inline-block h-2 w-2 rounded-full bg-slate-600" />
}

function SourceBadge({ source }: { source: string }) {
  const colours: Record<string, string> = {
    maya:      'border-blue-500/40 bg-blue-950/40 text-blue-300',
    bizportal: 'border-violet-500/40 bg-violet-950/40 text-violet-300',
    edgar:     'border-amber-500/40 bg-amber-950/40 text-amber-300',
    fmp:       'border-slate-500/40 bg-slate-800/60 text-slate-300',
  }
  const cls = colours[source] ?? 'border-slate-500/40 bg-slate-800/60 text-slate-300'
  return (
    <span className={`rounded border px-1.5 py-0.5 font-mono text-[9px] uppercase tracking-wide ${cls}`}>
      {source}
    </span>
  )
}

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime()
  const mins = Math.floor(diff / 60_000)
  if (mins < 1) return 'just now'
  if (mins < 60) return `${mins}m ago`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h ago`
  return `${Math.floor(hrs / 24)}d ago`
}

interface Props {
  filterSymbol?: string
}

export function MarketPulseFeed({ filterSymbol }: Props) {
  const [items, setItems] = useState<NewsItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const intervalRef = useRef<number | null>(null)

  const load = useCallback(async () => {
    try {
      const data = await fetchNewsFeed(60, filterSymbol)
      setItems(data)
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load news')
    } finally {
      setLoading(false)
    }
  }, [filterSymbol])

  useEffect(() => {
    load()
    intervalRef.current = window.setInterval(load, POLL_MS)
    return () => {
      if (intervalRef.current !== null) window.clearInterval(intervalRef.current)
    }
  }, [load])

  return (
    <div className="flex flex-col rounded-2xl border border-slate-800/90 bg-terminal-panel/90 shadow-xl ring-1 ring-white/5">
      <div className="flex items-center justify-between border-b border-slate-800/80 px-4 py-2.5">
        <div>
          <p className="font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-400/80">
            Market Pulse
          </p>
          <p className="text-xs text-slate-500">Live news feed · auto-refresh 30s</p>
        </div>
        {loading && items.length === 0 && (
          <span className="font-mono text-[10px] text-slate-600 animate-pulse">Loading…</span>
        )}
      </div>

      {error && (
        <p className="px-4 py-3 text-xs text-rose-400">{error}</p>
      )}

      <div className="flex-1 overflow-y-auto" style={{ maxHeight: 420 }}>
        {!loading && items.length === 0 && !error && (
          <p className="px-4 py-6 text-center text-sm text-slate-600">
            No news yet — the engine polls every 60 s.
          </p>
        )}
        <ul className="divide-y divide-slate-800/60">
          {items.map(item => (
            <li
              key={item.id}
              className={`flex gap-3 px-4 py-3 transition hover:bg-slate-800/30 ${item.high_priority ? 'bg-amber-950/20' : ''}`}
            >
              <div className="mt-1 shrink-0">
                <SentimentIcon sentiment={item.sentiment} highPriority={item.high_priority} />
              </div>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <SourceBadge source={item.source} />
                  {item.symbol && (
                    <span className="font-mono text-[10px] font-semibold text-white">{item.symbol}</span>
                  )}
                  {item.high_priority && (
                    <span className="rounded border border-amber-500/40 bg-amber-950/40 px-1.5 py-0.5 font-mono text-[9px] uppercase tracking-wide text-amber-300">
                      High Priority Buy
                    </span>
                  )}
                  {(item.keywords ?? []).map(kw => (
                    <span key={kw} className="rounded border border-emerald-700/40 bg-emerald-950/30 px-1.5 py-0.5 font-mono text-[9px] text-emerald-400">
                      {kw}
                    </span>
                  ))}
                </div>
                {item.url ? (
                  <a
                    href={item.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="mt-1 block text-sm font-medium text-slate-200 hover:text-white hover:underline"
                  >
                    {item.headline}
                  </a>
                ) : (
                  <p className="mt-1 text-sm font-medium text-slate-200">{item.headline}</p>
                )}
                {item.summary && (
                  <p className="mt-0.5 line-clamp-2 text-xs text-slate-500">{item.summary}</p>
                )}
                <p className="mt-1 font-mono text-[10px] text-slate-600">{timeAgo(item.published_at)}</p>
              </div>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}
