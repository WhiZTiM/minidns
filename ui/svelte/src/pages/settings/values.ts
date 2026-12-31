import type { Setting } from '../../api/settings'

const units: Record<string, string> = { ms: 'milliseconds', s: 'seconds', m: 'minutes' }

export function getValue({ value, builtIn }: Setting) {
  return value ?? builtIn
}

// describeValue says a value in words, and leaves a size as it is written.
export function describeValue(value: string, { options }: Setting) {
  const option = options?.find((other) => other.value === value)
  if (option) return option.text
  const [, count, unit] = /^(\d+)(ms|s|m)$/.exec(value) ?? []
  return unit ? `${count} ${units[unit]}` : value
}

// Whether describeValue returns it as it is written.
export function isLiteral(value: string, setting: Setting) {
  return describeValue(value, setting) === value
}

export function describeSource({ value, isReadOnly }: Setting, isAlone: boolean) {
  if (isReadOnly) return 'config.yaml, read only'
  if (value === undefined) return 'Built in'
  return isAlone ? 'Set here' : 'Set for all nodes'
}

// describeNodes says how many nodes have a value of their own: "pi-2 uses 16MB". Undefined if none has.
export function describeNodes(setting: Setting) {
  const values = Object.entries(setting.nodeValues ?? {})
  if (values.length === 0) return undefined
  if (values.length > 1) return `${values.length} nodes differ`
  return `${values[0][0]} uses ${describeValue(values[0][1], setting)}`
}
