const base = import.meta.env.VITE_API_BASE ?? ''

export type WatchlistItem = {
  symbol: string
  price: number
  currency: string
  rsi_14?: number
  intrinsic_value?: number
  margin_of_safety_pct?: number
  analyze_ok: boolean
  analyze_error?: string
}

export type WatchlistResponse = {
  symbols: string[]
  items: WatchlistItem[]
}

export async function fetchWatchlist(): Promise<WatchlistResponse> {
  const res = await fetch(`${base}/api/v1/watchlist`)
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const msg =
      typeof err === 'object' && err && 'error' in err ? String((err as { error: string }).error) : res.statusText
    throw new Error(msg || `HTTP ${res.status}`)
  }
  return res.json() as Promise<WatchlistResponse>
}

export async function postWatchlist(symbol: string, action: 'add' | 'remove'): Promise<WatchlistResponse> {
  const res = await fetch(`${base}/api/v1/watchlist`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ symbol, action }),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const msg =
      typeof err === 'object' && err && 'error' in err ? String((err as { error: string }).error) : res.statusText
    throw new Error(msg || `HTTP ${res.status}`)
  }
  return res.json() as Promise<WatchlistResponse>
}
