import { useCallback, useEffect, useRef, useState } from 'react'
import { fetchSymbolSearch, type SymbolSearchHit } from '../api/search'

type Props = {
  value: string
  onChange: (v: string) => void
  onSelectSymbol: (symbol: string) => void
  disabled?: boolean
}

function useDebouncedValue<T>(value: T, ms: number): T {
  const [d, setD] = useState(value)
  useEffect(() => {
    const id = window.setTimeout(() => setD(value), ms)
    return () => window.clearTimeout(id)
  }, [value, ms])
  return d
}

export function SymbolSearchBar({ value, onChange, onSelectSymbol, disabled }: Props) {
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [hits, setHits] = useState<SymbolSearchHit[]>([])
  const [highlight, setHighlight] = useState(0)
  const rootRef = useRef<HTMLDivElement>(null)
  const debounced = useDebouncedValue(value.trim(), 280)

  useEffect(() => {
    if (debounced.length < 2) {
      setHits([])
      setLoading(false)
      return
    }
    const ac = new AbortController()
    setLoading(true)
    fetchSymbolSearch(debounced)
      .then((rows) => {
        if (!ac.signal.aborted) {
          setHits(rows.slice(0, 12))
          setHighlight(0)
        }
      })
      .catch(() => {
        if (!ac.signal.aborted) setHits([])
      })
      .finally(() => {
        if (!ac.signal.aborted) setLoading(false)
      })
    return () => ac.abort()
  }, [debounced])

  useEffect(() => {
    const onDoc = (e: MouseEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onDoc)
    return () => document.removeEventListener('mousedown', onDoc)
  }, [])

  const pick = useCallback(
    (symbol: string) => {
      const s = symbol.trim().toUpperCase()
      if (!s) return
      onChange(s)
      setOpen(false)
      setHits([])
      onSelectSymbol(s)
    },
    [onChange, onSelectSymbol],
  )

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (!open || hits.length === 0) {
      if (e.key === 'Enter') {
        e.preventDefault()
        const s = value.trim().toUpperCase()
        if (s) onSelectSymbol(s)
      }
      return
    }
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setHighlight((i) => Math.min(i + 1, hits.length - 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setHighlight((i) => Math.max(i - 1, 0))
    } else if (e.key === 'Enter') {
      e.preventDefault()
      pick(hits[highlight]?.symbol ?? value)
    } else if (e.key === 'Escape') {
      setOpen(false)
    }
  }

  const showDropdown = open && debounced.length >= 2 && (loading || hits.length > 0)

  return (
    <div ref={rootRef} className="relative w-full max-w-lg flex-1">
      <label htmlFor="sym-search" className="sr-only">
        Search symbol or company
      </label>
      <div className="relative">
        <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 font-mono text-xs text-slate-500">
          ⌕
        </span>
        <input
          id="sym-search"
          value={value}
          disabled={disabled}
          onChange={(e) => {
            onChange(e.target.value)
            setOpen(true)
          }}
          onFocus={() => setOpen(true)}
          onKeyDown={onKeyDown}
          placeholder="Symbol or company (e.g. Apple)"
          autoComplete="off"
          spellCheck={false}
          className="h-11 w-full rounded-lg border border-slate-700 bg-terminal-panel pl-9 pr-4 font-mono text-sm text-white placeholder:text-slate-600 outline-none ring-emerald-500/30 transition focus:border-emerald-500/45 focus:ring-2 disabled:opacity-50"
        />
        {loading && (
          <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 font-mono text-[10px] text-slate-500">
            …
          </span>
        )}
      </div>

      {showDropdown && (
        <ul
          className="absolute z-50 mt-1 max-h-72 w-full overflow-auto rounded-lg border border-slate-700 bg-[#0c1222] py-1 shadow-xl shadow-black/50 ring-1 ring-white/5"
          role="listbox"
        >
          {hits.map((h, i) => (
            <li key={`${h.symbol}-${i}`}>
              <button
                type="button"
                role="option"
                aria-selected={i === highlight}
                className={`flex w-full flex-col items-start gap-0.5 px-3 py-2 text-left font-mono text-xs transition hover:bg-slate-800/80 ${
                  i === highlight ? 'bg-slate-800/90' : ''
                }`}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => pick(h.symbol)}
              >
                <span className="font-semibold text-emerald-300">{h.symbol}</span>
                <span className="text-[11px] leading-snug text-slate-400">
                  {h.name}
                  {h.exchange ? <span className="text-slate-600"> · {h.exchange}</span> : null}
                </span>
              </button>
            </li>
          ))}
          {loading && hits.length === 0 && (
            <li className="px-3 py-2 font-mono text-xs text-slate-500">Searching…</li>
          )}
        </ul>
      )}
    </div>
  )
}
