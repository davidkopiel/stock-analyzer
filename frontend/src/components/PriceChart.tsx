import { useEffect, useRef } from 'react'
import {
  CandlestickSeries,
  ColorType,
  createChart,
  type CandlestickData,
  type IChartApi,
  type ISeriesApi,
  type UTCTimestamp,
} from 'lightweight-charts'

function mulberry32(seed: number) {
  return function () {
    let t = (seed += 0x6d2b79f5)
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

/** Synthetic daily candles anchored to the live quote for MVP visualization. */
export function buildMockCandles(lastClose: number, symbol: string, barCount = 48): CandlestickData[] {
  const rand = mulberry32(
    [...symbol.toUpperCase()].reduce((acc, ch) => acc + ch.charCodeAt(0), 0) + Math.floor(lastClose * 100),
  )
  const out: CandlestickData[] = []
  let price = lastClose * (0.88 + rand() * 0.08)
  const end = new Date()
  end.setUTCHours(0, 0, 0, 0)

  for (let i = barCount - 1; i >= 0; i--) {
    const d = new Date(end)
    d.setUTCDate(d.getUTCDate() - i)
    const time = (Math.floor(d.getTime() / 1000) as UTCTimestamp)

    const open = price
    const drift = (rand() - 0.48) * 0.028 * open
    let close = open + drift
    const wickUp = rand() * 0.012 * open
    const wickDn = rand() * 0.012 * open
    const high = Math.max(open, close) + wickUp
    const low = Math.min(open, close) - wickDn

    out.push({ time, open, high, low, close })
    price = close
  }

  const last = out[out.length - 1]
  if (last) {
    last.close = lastClose
    last.high = Math.max(last.high, lastClose)
    last.low = Math.min(last.low, lastClose)
  }
  return out
}

type Props = {
  symbol: string
  lastPrice: number | null
  height?: number
}

export function PriceChart({ symbol, lastPrice, height = 400 }: Props) {
  const wrapRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<IChartApi | null>(null)
  const seriesRef = useRef<ISeriesApi<'Candlestick'> | null>(null)

  useEffect(() => {
    const el = wrapRef.current
    if (!el) return

    const chart = createChart(el, {
      layout: {
        background: { type: ColorType.Solid, color: '#0b1220' },
        textColor: '#94a3b8',
        fontFamily: "'DM Sans', system-ui, sans-serif",
        fontSize: 12,
      },
      grid: {
        vertLines: { color: 'rgba(30, 41, 59, 0.6)' },
        horzLines: { color: 'rgba(30, 41, 59, 0.6)' },
      },
      rightPriceScale: {
        borderColor: '#1e293b',
        scaleMargins: { top: 0.08, bottom: 0.12 },
      },
      timeScale: {
        borderColor: '#1e293b',
        timeVisible: true,
        secondsVisible: false,
      },
      crosshair: {
        vertLine: { color: 'rgba(148, 163, 184, 0.35)', labelBackgroundColor: '#334155' },
        horzLine: { color: 'rgba(148, 163, 184, 0.35)', labelBackgroundColor: '#334155' },
      },
      width: el.clientWidth,
      height,
    })

    const series = chart.addSeries(CandlestickSeries, {
      upColor: '#34d399',
      downColor: '#fb7185',
      borderUpColor: '#34d399',
      borderDownColor: '#fb7185',
      wickUpColor: '#34d399',
      wickDownColor: '#fb7185',
    })

    chartRef.current = chart
    seriesRef.current = series

    const ro = new ResizeObserver(() => {
      chart.applyOptions({ width: el.clientWidth, height })
    })
    ro.observe(el)

    return () => {
      ro.disconnect()
      chart.remove()
      chartRef.current = null
      seriesRef.current = null
    }
  }, [height, symbol])

  useEffect(() => {
    if (!seriesRef.current || lastPrice == null) return
    seriesRef.current.setData(buildMockCandles(lastPrice, symbol))
    chartRef.current?.timeScale().fitContent()
  }, [lastPrice, symbol])

  return (
    <div
      ref={wrapRef}
      className="relative min-h-[320px] w-full overflow-hidden rounded-lg border border-slate-800/80 bg-[#0b1220]"
      style={{ height }}
    />
  )
}
