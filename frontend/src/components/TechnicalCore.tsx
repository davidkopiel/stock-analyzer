import type { Module1TechnicalIndicators } from '../api/analyze'

type Props = { tech: Module1TechnicalIndicators; currency: string; price: number }

function fmt(n: number | undefined, digits = 2) {
  if (n === undefined || Number.isNaN(n)) return '—'
  return n.toFixed(digits)
}

function fmtPct(n: number | undefined) {
  if (n === undefined || Number.isNaN(n)) return '—'
  const sign = n > 0 ? '+' : ''
  return `${sign}${n.toFixed(2)}%`
}

function rsiColor(regime: string) {
  if (regime === 'overbought') return 'text-rose-400'
  if (regime === 'oversold') return 'text-emerald-400'
  if (regime === 'neutral') return 'text-slate-200'
  return 'text-slate-500'
}

function macdLabel(cross: string) {
  switch (cross) {
    case 'bullish_cross':
      return { text: 'Bullish cross (MACD > signal)', tone: 'text-emerald-400' }
    case 'bearish_cross':
      return { text: 'Bearish cross (MACD < signal)', tone: 'text-rose-400' }
    case 'bullish_bias':
      return { text: 'MACD above signal (no fresh cross)', tone: 'text-emerald-400/90' }
    case 'bearish_bias':
      return { text: 'MACD below signal (no fresh cross)', tone: 'text-rose-400/90' }
    default:
      return { text: 'Insufficient history', tone: 'text-slate-500' }
  }
}

function rowTone(pct: number | undefined) {
  if (pct === undefined || Number.isNaN(pct)) return 'text-slate-400'
  if (pct > 0) return 'text-emerald-400'
  if (pct < 0) return 'text-rose-400'
  return 'text-slate-200'
}

export function TechnicalCore({ tech, currency, price }: Props) {
  const macd = macdLabel(tech.macd_crossover)
  return (
    <div className="rounded-2xl border border-slate-800/90 bg-terminal-panel/80 p-5 shadow-lg ring-1 ring-white/5 backdrop-blur-sm">
      <div className="flex items-baseline justify-between gap-3 border-b border-slate-800/80 pb-3">
        <h3 className="text-sm font-semibold tracking-tight text-white">Technical core</h3>
        <span className="font-mono text-[10px] uppercase tracking-wider text-slate-500">
          {currency} · last {fmt(price, 2)}
        </span>
      </div>

      <div className="mt-4 grid gap-5 sm:grid-cols-2">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">RSI (14)</p>
          <p className={`mt-1 font-mono text-2xl font-semibold tabular-nums ${rsiColor(tech.rsi_regime)}`}>
            {fmt(tech.rsi_14, 2)}
          </p>
          <p className={`mt-1 text-xs font-medium capitalize ${rsiColor(tech.rsi_regime)}`}>
            {tech.rsi_regime.replace(/_/g, ' ')}
          </p>
        </div>

        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">MACD (12, 26, 9)</p>
          <p className={`mt-1 text-sm font-medium leading-snug ${macd.tone}`}>{macd.text}</p>
          <div className="mt-2 grid grid-cols-3 gap-2 font-mono text-[11px] text-slate-400">
            <div>
              <p className="text-slate-600">Line</p>
              <p className="tabular-nums text-slate-300">{fmt(tech.macd_line, 4)}</p>
            </div>
            <div>
              <p className="text-slate-600">Signal</p>
              <p className="tabular-nums text-slate-300">{fmt(tech.macd_signal, 4)}</p>
            </div>
            <div>
              <p className="text-slate-600">Hist</p>
              <p
                className={`tabular-nums ${(tech.macd_histogram ?? 0) >= 0 ? 'text-emerald-400' : 'text-rose-400'}`}
              >
                {fmt(tech.macd_histogram, 4)}
              </p>
            </div>
          </div>
        </div>
      </div>

      <div className="mt-5 border-t border-slate-800/80 pt-4">
        <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">Price vs moving averages</p>
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[280px] border-collapse text-left text-sm">
            <thead>
              <tr className="font-mono text-[10px] uppercase tracking-wider text-slate-600">
                <th className="pb-2 pr-3 font-medium">MA</th>
                <th className="pb-2 pr-3 font-medium">Level</th>
                <th className="pb-2 font-medium">vs spot</th>
              </tr>
            </thead>
            <tbody className="font-mono text-xs tabular-nums">
              <tr className="border-t border-slate-800/60">
                <td className="py-2 pr-3 text-slate-400">10d</td>
                <td className="py-2 pr-3 text-slate-200">{fmt(tech.sma_10)}</td>
                <td className={`py-2 ${rowTone(tech.price_vs_sma_10_pct)}`}>{fmtPct(tech.price_vs_sma_10_pct)}</td>
              </tr>
              <tr className="border-t border-slate-800/60">
                <td className="py-2 pr-3 text-slate-400">20d</td>
                <td className="py-2 pr-3 text-slate-200">{fmt(tech.sma_20)}</td>
                <td className={`py-2 ${rowTone(tech.price_vs_sma_20_pct)}`}>{fmtPct(tech.price_vs_sma_20_pct)}</td>
              </tr>
              <tr className="border-t border-slate-800/60">
                <td className="py-2 pr-3 text-slate-400">50d</td>
                <td className="py-2 pr-3 text-slate-200">{fmt(tech.sma_50)}</td>
                <td className={`py-2 ${rowTone(tech.price_vs_sma_50_pct)}`}>{fmtPct(tech.price_vs_sma_50_pct)}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
