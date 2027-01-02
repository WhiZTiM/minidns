const wholeNumber = new Intl.NumberFormat('en-US')
const percentage = new Intl.NumberFormat('en-US', { style: 'percent', maximumFractionDigits: 1 })
const list = new Intl.ListFormat('en-GB')
const clockTime = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })
const clockSeconds = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
const age = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

export function formatCount(n: number): string {
  return wholeNumber.format(n)
}

export function formatPercent(share: number): string {
  return percentage.format(share)
}

export function formatNames(names: string[]): string {
  return list.format(names)
}

export function formatTime(time: number): string {
  return clockTime.format(time)
}

export function formatMinutes(n: number): string {
  return `${n} ${n === 1 ? 'minute' : 'minutes'}`
}

// "4 minutes", "11 hours", "23 days"
export function formatDuration(milliseconds: number): string {
  const minutes = Math.floor(milliseconds / 60_000)
  if (minutes < 60) return formatMinutes(minutes)
  const hours = Math.floor(minutes / 60)
  if (hours < 48) return `${hours} ${hours === 1 ? 'hour' : 'hours'}`
  return `${Math.floor(hours / 24)} days`
}

export function formatTimeWithSeconds(time: number): string {
  return clockSeconds.format(time)
}

// For a narrow place: "3 min ago"
export function formatShortAge(time: number): string {
  const minutes = Math.floor((Date.now() - time) / 60_000)
  return minutes < 1 ? 'just now' : `${minutes} min ago`
}

// "just now", "3 hours ago", "yesterday", "5 months ago"
export function formatAge(time: number): string {
  const minutes = (Date.now() - time) / 60_000
  if (minutes < 1) return 'just now'
  if (minutes < 60) return age.format(-Math.floor(minutes), 'minute')
  const hours = minutes / 60
  if (hours < 24) return age.format(-Math.floor(hours), 'hour')
  const days = Math.floor(hours / 24)
  if (days < 14) return age.format(-days, 'day')
  return days < 60 ? age.format(-Math.floor(days / 7), 'week') : age.format(-Math.floor(days / 30), 'month')
}
