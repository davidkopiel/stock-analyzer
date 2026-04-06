const base = import.meta.env.VITE_API_BASE ?? ''

export type SymbolSearchHit = {
  symbol: string
  name: string
  exchange: string
}

export async function fetchSymbolSearch(query: string): Promise<SymbolSearchHit[]> {
  const q = new URLSearchParams({ query: query.trim() })
  const res = await fetch(`${base}/api/v1/search?${q.toString()}`)
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const msg =
      typeof err === 'object' && err && 'error' in err ? String((err as { error: string }).error) : res.statusText
    throw new Error(msg || `HTTP ${res.status}`)
  }
  return res.json() as Promise<SymbolSearchHit[]>
}
