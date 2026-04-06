const base = import.meta.env.VITE_API_BASE ?? ''

export type Quote = {
  symbol: string
  currency: string
  price: number
  /** Intraday / regular session change % when provided */
  change_percent?: number
  /** Alias for UI; falls back to `change_percent` or a small mock if missing */
  daily_change_percent?: number
  volume: number
  as_of: string
  cached: boolean
}

/** Stable mock when API omits change fields (MVP). */
export function effectiveChangePercent(q: Quote): number {
  const a = q.daily_change_percent
  const b = q.change_percent
  if (typeof a === 'number' && Number.isFinite(a)) return a
  if (typeof b === 'number' && Number.isFinite(b)) return b
  const seed = [...q.symbol.toUpperCase()].reduce((s, c) => s + c.charCodeAt(0), 0)
  return ((seed % 17) - 8) * 0.35
}

export async function fetchQuote(symbol: string): Promise<Quote> {
  const q = new URLSearchParams({ symbol: symbol.trim() || 'FROG' })
  const res = await fetch(`${base}/api/v1/quote?${q.toString()}`)
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const msg = typeof err === 'object' && err && 'error' in err ? String((err as { error: string }).error) : res.statusText
    throw new Error(msg || `HTTP ${res.status}`)
  }
  return res.json() as Promise<Quote>
}
