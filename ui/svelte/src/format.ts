const wholeNumber = new Intl.NumberFormat('en-US')
const percentage = new Intl.NumberFormat('en-US', { style: 'percent', maximumFractionDigits: 1 })
const list = new Intl.ListFormat('en-GB')
const clockTime = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })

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
