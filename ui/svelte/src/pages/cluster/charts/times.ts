import type { Measurements, Period } from '../../../api/measurements'
import { formatTime } from '../../../format'

export const periods: Record<Period, string> = {
  '1h': 'Last hour',
  '24h': 'Last 24 hours',
  '7d': 'Last 7 days',
  '30d': 'Last 30 days',
}

export const stepNames: Record<Period, string> = {
  '1h': 'minute',
  '24h': '10 minutes',
  '7d': 'hour',
  '30d': '6 hours',
}

const weekday = new Intl.DateTimeFormat('en-GB', { weekday: 'short' })
const date = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short' })
const fullDate = new Intl.DateTimeFormat('en-GB', { weekday: 'short', day: 'numeric', month: 'short' })

// formatMoment leaves the day out where the time alone is clear.
export function formatMoment(time: number, period: Period) {
  return period === '1h' || period === '24h' ? formatTime(time) : `${fullDate.format(time)}, ${formatTime(time)}`
}

// getTicks says under which steps the axis has a time.
export function getTicks({ times, period }: Measurements): { index: number; text: string }[] {
  return times.flatMap((time, index) => {
    if (index === 0) return []
    const [before, now] = [new Date(times[index - 1]), new Date(time)]
    const isNewDay = before.getDate() !== now.getDate()
    switch (period) {
      case '1h':
        return now.getMinutes() % 15 === 0 ? [{ index, text: formatTime(time) }] : []
      case '24h': {
        const quarter = Math.floor(now.getHours() / 6)
        const isNewQuarter = Math.floor(before.getHours() / 6) !== quarter
        return isNewQuarter ? [{ index, text: `${String(quarter * 6).padStart(2, '0')}:00` }] : []
      }
      case '7d':
        return isNewDay ? [{ index, text: weekday.format(time) }] : []
      case '30d':
        return isNewDay && now.getDate() % 7 === 1 ? [{ index, text: date.format(time) }] : []
    }
  })
}

// findStep gives the step that a moment belongs to.
export function findStep({ times }: Measurements, moment: number) {
  return Math.max(0, times.findIndex((time) => moment <= time))
}
