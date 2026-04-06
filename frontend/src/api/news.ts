const BASE = '/api/v1'

export type NewsSentiment = 'positive' | 'negative' | 'neutral'

export interface NewsItem {
  id: string
  source: 'maya' | 'bizportal' | 'edgar' | 'fmp' | string
  symbol?: string
  headline: string
  summary?: string
  url?: string
  published_at: string
  fetched_at: string
  sentiment: NewsSentiment
  keywords?: string[]
  high_priority: boolean
}

export async function fetchNewsFeed(limit = 50, symbol?: string): Promise<NewsItem[]> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (symbol) params.set('symbol', symbol)
  const res = await fetch(`${BASE}/news?${params}`)
  if (!res.ok) throw new Error(`news feed: ${res.status}`)
  return res.json()
}
