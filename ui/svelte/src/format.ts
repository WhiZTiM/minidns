const wholeNumber = new Intl.NumberFormat('en-US')
const percentage = new Intl.NumberFormat('en-US', { style: 'percent', maximumFractionDigits: 1 })
const list = new Intl.ListFormat('en-GB')
const clockTime = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })

export const formatCount = (n: number) => wholeNumber.format(n)
export const formatPercent = (share: number) => percentage.format(share)
export const formatNames = (names: string[]) => list.format(names)
export const formatTime = (time: number) => clockTime.format(time)
export const formatMinutes = (n: number) => `${n} ${n === 1 ? 'minute' : 'minutes'}`
