const base = import.meta.env.VITE_API_BASE ?? ''

export type Module1CurrentData = {
  symbol: string
  price: number
  currency: string
  change_percent: number
  volume: number
  as_of: string
  history_bars: number
  history_range: string
  history_interval: string
}

export type Module1TechnicalIndicators = {
  sma_10?: number
  sma_20?: number
  sma_50?: number
  price_vs_sma_10_pct?: number
  price_vs_sma_20_pct?: number
  price_vs_sma_50_pct?: number
  rsi_14?: number
  rsi_regime: string
  macd_line?: number
  macd_signal?: number
  macd_histogram?: number
  macd_crossover: string
  macd_above_signal: boolean
}

export type Module1Fundamentals = {
  trailing_eps?: number
  pe_ratio?: number
}

export type Module1Graham = {
  intrinsic_value?: number
  margin_of_safety_pct?: number
  eps_used?: number
  eps_source?: string
  growth_rate_pct_assumed: number
  growth_source?: string
  formula: string
  data_quality_note?: string
}

export type Module1Response = {
  current_data: Module1CurrentData
  technical_indicators: Module1TechnicalIndicators
  value_models: {
    fundamentals: Module1Fundamentals
    graham: Module1Graham
  }
  cached: boolean
}

export async function fetchAnalyze(symbol: string): Promise<Module1Response> {
  const q = new URLSearchParams({ symbol: symbol.trim() || 'FROG' })
  const res = await fetch(`${base}/api/v1/analyze?${q.toString()}`)
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const msg =
      typeof err === 'object' && err && 'error' in err ? String((err as { error: string }).error) : res.statusText
    throw new Error(msg || `HTTP ${res.status}`)
  }
  return res.json() as Promise<Module1Response>
}
