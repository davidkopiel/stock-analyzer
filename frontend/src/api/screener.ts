const BASE = '/api/v1'

export interface ScreenerCandidate {
  symbol: string
  name: string
  exchange: string
  price: number
  market_cap: number
  pe_ratio: number
  operating_margin_pct: number
  revenue_growth_pct: number
  eps: number
  intrinsic_value: number
  margin_of_safety_pct: number
  council_score: number
}

export interface DailyScreenerResult {
  run_at: string
  top_picks: ScreenerCandidate[]
  total_scanned: number
  total_passed: number
}

export interface ScreenerNoData {
  status: 'no_data'
  message: string
}

export async function fetchDailyScreener(): Promise<DailyScreenerResult | ScreenerNoData> {
  const res = await fetch(`${BASE}/screener/daily`)
  if (!res.ok) throw new Error(`screener: ${res.status}`)
  return res.json()
}

export function isNoData(r: DailyScreenerResult | ScreenerNoData): r is ScreenerNoData {
  return (r as ScreenerNoData).status === 'no_data'
}
