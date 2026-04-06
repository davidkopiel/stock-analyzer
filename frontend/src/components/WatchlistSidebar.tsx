import type { WatchlistItem } from '../api/watchlist'

type Props = {
  items: WatchlistItem[]
  activeSymbol: string
  onSelectSymbol: (symbol: string) => void
  loading: boolean
  onRefresh: () => void
}

function formatCompactPrice(n: number, currency: string) {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency?.length === 3 ? currency : 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(n)
}

function statusDot(item: WatchlistItem) {
  if (!item.analyze_ok) {
    return { color: 'bg-slate-600', label: 'No data' }
  }
  const mos = item.margin_of_safety_pct
  if (mos != null && !Number.isNaN(mos) && mos > 5) {
    return { color: 'bg-emerald-400 shadow-[0_0_10px_rgba(52,211,153,0.55)]', label: 'Strong margin vs Graham' }
  }
  if (mos != null && !Number.isNaN(mos) && mos > 0) {
    return { color: 'bg-amber-400', label: 'Positive margin of safety' }
  }
  return { color: 'bg-slate-500', label: 'Neutral / no MOS' }
}

export function WatchlistSidebar({ items, activeSymbol, onSelectSymbol, loading, onRefresh }: Props) {
  return (
    <aside className="flex w-64 shrink-0 flex-col border-r border-slate-800/90 bg-black/25 backdrop-blur-sm">
      <div className="flex items-center justify-between border-b border-slate-800/80 px-3 py-2.5">
        <p className="font-mono text-[10px] font-semibold uppercase tracking-wider text-slate-400">Watchlist</p>
        <button
          type="button"
          onClick={onRefresh}
          disabled={loading}
          className="rounded px-2 py-1 font-mono text-[10px] text-slate-500 transition hover:bg-slate-800/80 hover:text-slate-300 disabled:opacity-40"
        >
          Refresh
        </button>
      </div>
      <div className="flex-1 overflow-y-auto px-2 py-2">
        {loading && items.length === 0 ? (
          <p className="px-2 py-4 font-mono text-xs text-slate-600">Loading…</p>
        ) : items.length === 0 ? (
          <p className="px-2 py-4 text-xs leading-relaxed text-slate-600">No symbols yet. Add from the quote card.</p>
        ) : (
          <ul className="space-y-1">
            {items.map((item) => {
              const dot = statusDot(item)
              const active = item.symbol === activeSymbol
              return (
                <li key={item.symbol}>
                  <button
                    type="button"
                    onClick={() => onSelectSymbol(item.symbol)}
                    className={`flex w-full items-center gap-2 rounded-lg px-2 py-2 text-left transition ${
                      active ? 'bg-emerald-500/10 ring-1 ring-emerald-500/30' : 'hover:bg-slate-800/50'
                    }`}
                  >
                    <span
                      className={`h-2 w-2 shrink-0 rounded-full ${dot.color}`}
                      title={dot.label}
                      aria-label={dot.label}
                    />
                    <div className="min-w-0 flex-1">
                      <p className="truncate font-mono text-sm font-semibold text-white">{item.symbol}</p>
                      <p className="truncate font-mono text-[11px] text-slate-500">
                        {item.analyze_ok
                          ? formatCompactPrice(item.price, item.currency)
                          : item.analyze_error ?? '—'}
                      </p>
                    </div>
                  </button>
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </aside>
  )
}
