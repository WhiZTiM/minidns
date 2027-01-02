// The numbers of the charts with their units.

export function formatShare(percent: number) {
  return `${percent.toFixed(1)}%`
}

export function formatMB(amount: number) {
  if (amount >= 1000) return `${(amount / 1000).toFixed(1)} GB`
  return `${amount > 0 && amount < 10 ? amount.toFixed(1) : Math.round(amount)} MB`
}

export function formatGB(amount: number) {
  return `${amount.toFixed(1)} GB`
}

export function formatDegrees(degrees: number) {
  return `${Math.round(degrees)} °C`
}

export function formatMilliseconds(time: number) {
  return `${time < 10 ? time.toFixed(1) : Math.round(time)} ms`
}
