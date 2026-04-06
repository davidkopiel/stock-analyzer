import type { WatchlistResponse } from './watchlist'

const BASE = '/api/v1'

export async function fetchPortfolio(): Promise<WatchlistResponse> {
  const res = await fetch(`${BASE}/portfolio`)
  if (!res.ok) throw new Error(`portfolio: ${res.status}`)
  return res.json()
}

export async function postPortfolio(symbol: string, action: 'add' | 'remove'): Promise<WatchlistResponse> {
  const res = await fetch(`${BASE}/portfolio`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ symbol, action }),
  })
  if (!res.ok) throw new Error(`portfolio update: ${res.status}`)
  return res.json()
}
