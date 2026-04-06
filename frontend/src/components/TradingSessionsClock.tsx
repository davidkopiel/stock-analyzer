import { useMemo } from 'react'

interface Session {
  label: string
  tz: string
  openHour: number   // local time
  openMin: number
  closeHour: number
  closeMin: number
}

const SESSIONS: Session[] = [
  { label: 'TASE',  tz: 'Asia/Jerusalem',  openHour: 9,  openMin: 30, closeHour: 17, closeMin: 25 },
  { label: 'LSE',   tz: 'Europe/London',   openHour: 8,  openMin: 0,  closeHour: 16, closeMin: 30 },
  { label: 'NYSE',  tz: 'America/New_York', openHour: 9,  openMin: 30, closeHour: 16, closeMin: 0  },
]

function isOpen(session: Session, now: Date): boolean {
  // Get current hour+minute in the session's local timezone.
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone: session.tz,
    hour: 'numeric',
    minute: 'numeric',
    hour12: false,
  })
  const parts = formatter.formatToParts(now)
  const h = parseInt(parts.find(p => p.type === 'hour')?.value ?? '0', 10)
  const m = parseInt(parts.find(p => p.type === 'minute')?.value ?? '0', 10)
  const totalMin = h * 60 + m
  const openMin  = session.openHour * 60 + session.openMin
  const closeMin = session.closeHour * 60 + session.closeMin
  // Also exclude weekends.
  const dayFmt = new Intl.DateTimeFormat('en-US', { timeZone: session.tz, weekday: 'short' })
  const day = dayFmt.format(now)
  if (day === 'Sat' || day === 'Sun') return false
  return totalMin >= openMin && totalMin < closeMin
}

function localTime(tz: string, now: Date): string {
  return new Intl.DateTimeFormat('en-GB', {
    timeZone: tz,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(now)
}

interface Props {
  now: Date
}

export function TradingSessionsClock({ now }: Props) {
  const sessions = useMemo(() => SESSIONS.map(s => ({
    ...s,
    open: isOpen(s, now),
    localTime: localTime(s.tz, now),
  })), [now])

  return (
    <div className="flex items-center gap-3">
      {sessions.map(s => (
        <div key={s.label} className="flex items-center gap-1.5">
          <span
            className={`h-2 w-2 shrink-0 rounded-full ${s.open ? 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.7)]' : 'bg-slate-600'}`}
            title={s.open ? 'Open' : 'Closed'}
          />
          <span className="font-mono text-[11px] text-slate-400">
            {s.label}{' '}
            <span className={s.open ? 'text-emerald-400' : 'text-slate-600'}>
              {s.localTime}
            </span>
          </span>
        </div>
      ))}
    </div>
  )
}
