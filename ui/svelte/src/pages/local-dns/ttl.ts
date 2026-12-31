const usual = [60, 300, 1800, 3600, 86400]
const units = [
  { seconds: 86400, text: 'day' },
  { seconds: 3600, text: 'hour' },
  { seconds: 60, text: 'minute' },
  { seconds: 1, text: 'second' },
]

// How long devices remember an answer, for a Select. A time that was set in another way is offered too.
export function getTtlOptions(current?: number) {
  const all = current && !usual.includes(current) ? [...usual, current].sort((one, other) => one - other) : usual
  return all.map((seconds) => ({ value: String(seconds), text: describeTtl(seconds) }))
}

export function describeTtl(seconds: number): string {
  const unit = units.find((candidate) => seconds % candidate.seconds === 0)!
  const count = seconds / unit.seconds
  return `${count} ${unit.text}${count === 1 ? '' : 's'}`
}
