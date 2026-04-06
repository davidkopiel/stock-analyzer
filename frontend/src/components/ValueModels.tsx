import type { Module1Fundamentals, Module1Graham } from '../api/analyze'

type Props = {
  fundamentals: Module1Fundamentals
  graham: Module1Graham
  currentPrice: number
  currency: string
}

function fmt(n: number | undefined, digits = 2) {
  if (n === undefined || Number.isNaN(n)) return '—'
  return n.toFixed(digits)
}

function fmtMoney(n: number | undefined, currency: string) {
  if (n === undefined || Number.isNaN(n)) return '—'
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency.length === 3 ? currency : 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(n)
}

export function ValueModels({ fundamentals, graham, currentPrice, currency }: Props) {
  const mos = graham.margin_of_safety_pct
  const hasMos = mos !== undefined && !Number.isNaN(mos)
  const undervalued = hasMos && mos > 0
  const overvalued = hasMos && mos < 0

  return (
    <div className="rounded-2xl border border-slate-800/90 bg-terminal-panel/80 p-5 shadow-lg ring-1 ring-white/5 backdrop-blur-sm">
      <div className="border-b border-slate-800/80 pb-3">
        <h3 className="text-sm font-semibold tracking-tight text-white">Value models</h3>
        <p className="mt-1 text-xs text-slate-500">
          Graham intrinsic value · EPS from FMP <span className="font-mono">/stable/quote</span> · g = 5.00%
        </p>
      </div>

      <div className="mt-4 space-y-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">Graham intrinsic (IV)</p>
            <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-sky-300">
              {fmtMoney(graham.intrinsic_value, currency)}
            </p>
            <p className="mt-1 font-mono text-[11px] text-slate-500">
              EPS source: {graham.eps_source ? 'FMP quote' : '—'}
            </p>
          </div>
          <div>
            <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">Spot</p>
            <p className="mt-1 font-mono text-2xl font-semibold tabular-nums text-white">
              {fmtMoney(currentPrice, currency)}
            </p>
            <p
              className={`mt-1 font-mono text-sm font-semibold tabular-nums ${
                undervalued ? 'text-emerald-400' : overvalued ? 'text-rose-400' : 'text-slate-400'
              }`}
            >
              Margin of safety: {hasMos ? `${mos > 0 ? '+' : ''}${mos.toFixed(2)}%` : '—'}
            </p>
          </div>
        </div>

        <div className="rounded-lg border border-slate-800/80 bg-black/20 px-3 py-2">
          <p className="font-mono text-[10px] uppercase tracking-wider text-slate-600">Model</p>
          <p className="mt-1 text-xs leading-relaxed text-slate-400">{graham.formula}</p>
          <p className="mt-2 font-mono text-[11px] text-slate-500">
            g: {graham.growth_rate_pct_assumed.toFixed(2)}% ({graham.growth_source ?? 'fixed'})
          </p>
          {graham.eps_used != null && (
            <p className="mt-1 font-mono text-[11px] text-slate-500">EPS: {fmt(graham.eps_used, 4)}</p>
          )}
        </div>

        {graham.data_quality_note && (
          <p className="rounded-md border border-amber-500/25 bg-amber-950/20 px-3 py-2 text-xs text-amber-200/90">
            {graham.data_quality_note}
          </p>
        )}

        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">Quote snapshot</p>
          <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-2 font-mono text-[11px]">
            <div>
              <dt className="text-slate-600">Trailing EPS</dt>
              <dd className="text-slate-300">{fmt(fundamentals.trailing_eps, 4)}</dd>
            </div>
            <div>
              <dt className="text-slate-600">P/E</dt>
              <dd className="text-slate-300">{fmt(fundamentals.pe_ratio, 2)}</dd>
            </div>
          </dl>
        </div>
      </div>
    </div>
  )
}
