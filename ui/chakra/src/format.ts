import type { Range } from './mock'

const percent = new Intl.NumberFormat('en-US', { style: 'percent', maximumFractionDigits: 1 })
const list = new Intl.ListFormat('en-US')

export const formatCount = (n: number) => n.toLocaleString('en-US')
export const formatShare = (share: number) => percent.format(share)
export const formatList = (names: string[]) => list.format(names)
export const formatMinutes = (n: number) => (n === 1 ? '1 minute' : `${n} minutes`)
export const formatClock = (time: number) =>
  new Date(time).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
export const formatRange = (range: Range) => (range === '24h' ? 'last 24 hours' : 'last 7 days')
