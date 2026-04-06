import { useCallback, useEffect, useState } from 'react'
import { fetchDailyScreener, isNoData, type DailyScreenerResult, type ScreenerCandidate } from '../api/screener'

function fmt(n: number, digits = 2) {
  return Number.isFinite(n) && n !== 0 ? n.toFixed(digits) : '—'
}

function ScoreBar({ score }: { score: number }) {
  // Max possible score ≈ 100 (50 MOS + 20 OM + 15 growth + 15 PE).
  const pct = Math.min(100, (score / 100) * 100)
  const color = pct > 60 ? 'bg-emerald-500' : pct > 35 ? 'bg-amber-400' : 'bg-slate-500'
  return (
    <div className="h-1.5 w-full rounded-full bg-slate-800">
      <div className={`h-1.5 rounded-full ${color} transition-all`} style={{ width: `${pct}%` }} />
    </div>
  )
}

function CandidateCard({ c, rank }: { c: ScreenerCandidate; rank: number }) {
  const hasMOS = c.intrinsic_value > 0
  const mosColor = c.margin_of_safety_pct > 20
    ? 'text-emerald-400'
    : c.margin_of_safety_pct > 0
    ? 'text-amber-400'
    : 'text-rose-400'

  return (
    <div className="rounded-xl border border-slate-800/90 bg-terminal-panel/80 p-4 ring-1 ring-white/5">
      <div className="flex items-start justify-between gap-2">
        <div>
          <div className="flex items-center gap-2">
            <span className="font-mono text-xs text-slate-500">#{rank}</span>
            <span className="font-mono text-base font-bold text-white">{c.symbol}</span>
            <span className="rounded border border-slate-700/60 bg-slate-800/60 px-1.5 py-0.5 font-mono text-[9px] uppercase text-slate-400">
              {c.exchange}
            </span>
          </div>
          <p className="mt-0.5 text-xs text-slate-500 truncate max-w-[180px]">{c.name}</p>
        </div>
        <div className="text-right shrink-0">
          <p className="font-mono text-lg font-semibold text-white">${fmt(c.price)}</p>
          {hasMOS && (
            <p className={`font-mono text-xs font-semibold ${mosColor}`}>
              {c.margin_of_safety_pct > 0 ? '+' : ''}{fmt(c.margin_of_safety_pct)}% MOS
            </p>
          )}
        </div>
      </div>

      <div className="mt-3 grid grid-cols-3 gap-2 border-t border-slate-800/80 pt-3">
        <div>
          <p className="text-[10px] uppercase tracking-wide text-slate-600">P/E</p>
          <p className="font-mono text-sm text-slate-200">{fmt(c.pe_ratio, 1)}×</p>
        </div>
        <div>
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Op. Margin</p>
          <p className="font-mono text-sm text-slate-200">{fmt(c.operating_margin_pct, 1)}%</p>
        </div>
        <div>
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Rev. Growth</p>
          <p className="font-mono text-sm text-slate-200">{fmt(c.revenue_growth_pct, 1)}%</p>
        </div>
        {hasMOS && (
          <div className="col-span-3">
            <p className="text-[10px] uppercase tracking-wide text-slate-600">Graham IV</p>
            <p className="font-mono text-sm text-slate-200">${fmt(c.intrinsic_value)}</p>
          </div>
        )}
      </div>

      <div className="mt-3">
        <div className="flex items-center justify-between">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Council Score</p>
          <p className="font-mono text-[11px] text-slate-400">{fmt(c.council_score, 1)}</p>
        </div>
        <div className="mt-1">
          <ScoreBar score={c.council_score} />
        </div>
      </div>
    </div>
  )
}

export function DailyRecommendations() {
  const [result, setResult] = useState<DailyScreenerResult | null>(null)
  const [noData, setNoData] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await fetchDailyScreener()
      if (isNoData(data)) {
        setNoData(true)
        setResult(null)
      } else {
        setNoData(false)
        setResult(data)
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load screener')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  return (
    <div className="flex flex-col rounded-2xl border border-slate-800/90 bg-terminal-panel/90 shadow-xl ring-1 ring-white/5">
      <div className="flex items-center justify-between border-b border-slate-800/80 px-4 py-2.5">
        <div>
          <p className="font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-400/80">
            Daily Recommendations
          </p>
          <p className="text-xs text-slate-500">Council of Sages · Buffett / Graham criteria</p>
        </div>
        <button
          type="button"
          onClick={load}
          disabled={loading}
          className="rounded px-2 py-1 font-mono text-[10px] text-slate-500 transition hover:bg-slate-800/80 hover:text-slate-300 disabled:opacity-40"
        >
          Refresh
        </button>
      </div>

      <div className="p-4">
        {loading && (
          <div className="space-y-3">
            {[1, 2, 3].map(i => (
              <div key={i} className="h-24 animate-pulse rounded-xl bg-slate-800/60" />
            ))}
          </div>
        )}

        {!loading && error && (
          <p className="text-sm text-rose-400">{error}</p>
        )}

        {!loading && noData && (
          <div className="py-6 text-center">
            <p className="text-sm text-slate-500">Screener hasn't run yet today.</p>
            <p className="mt-1 text-xs text-slate-600">Runs daily at 06:00 UTC. Check back later or restart the server to trigger immediately.</p>
          </div>
        )}

        {!loading && result && (
          <>
            <div className="mb-3 flex items-center justify-between">
              <p className="text-xs text-slate-500">
                {result.total_passed} of {result.total_scanned} stocks passed · top {result.top_picks.length} shown
              </p>
              <p className="font-mono text-[10px] text-slate-600">
                {new Date(result.run_at).toLocaleString('en-GB', { dateStyle: 'short', timeStyle: 'short' })} UTC
              </p>
            </div>
            <div className="space-y-3">
              {result.top_picks.map((c, i) => (
                <CandidateCard key={c.symbol} c={c} rank={i + 1} />
              ))}
              {result.top_picks.length === 0 && (
                <p className="text-center text-sm text-slate-600">
                  No stocks met all criteria today.
                </p>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  )
}
