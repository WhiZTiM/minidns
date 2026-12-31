// Reads what a person types as an IPv4 or IPv6 address or range. Which clients a rule matches is decided by
// the server.

interface Prefix {
  // The usual way to write it: 192.0.2.140/26 becomes 192.0.2.128/26, and 192.0.2.5/32 becomes 192.0.2.5.
  text: string
  addressCount: bigint
}

export function readPrefix(typed: string): Prefix | undefined {
  // The longest IPv6 address has 45 characters.
  if (typed.length > 49) return undefined
  const [, address, length] = /^([0-9a-fA-F.:]+)(?:\/(\d{1,3}))?$/.exec(typed.trim()) ?? []
  if (!address) return undefined

  const isIPv6 = address.includes(':')
  const bits = isIPv6 ? 128 : 32
  const prefixLength = length === undefined ? bits : Number(length)
  const value = isIPv6 ? readIPv6(address) : readIPv4(address)
  if (value === undefined || prefixLength > bits) return undefined

  const hostBits = BigInt(bits - prefixLength)
  const first = (value >> hostBits) << hostBits
  const text = isIPv6 ? formatIPv6(first) : formatIPv4(first)
  return { text: hostBits === 0n ? text : `${text}/${prefixLength}`, addressCount: 1n << hostBits }
}

function readIPv4(address: string): bigint | undefined {
  const parts = address.split('.')
  // Some programs read 010 as 8, so a leading zero is refused.
  const isValid = parts.length === 4 && parts.every((part) => /^(0|[1-9]\d{0,2})$/.test(part) && Number(part) <= 255)
  return isValid ? parts.reduce((value, part) => value * 256n + BigInt(part), 0n) : undefined
}

function formatIPv4(value: bigint): string {
  return [24n, 16n, 8n, 0n].map((shift) => (value >> shift) & 255n).join('.')
}

// The browser knows the rules for shortening an IPv6 address, as part of a URL.
function shortenIPv6(address: string): string | undefined {
  try {
    return new URL(`http://[${address}]`).hostname.slice(1, -1)
  } catch {
    return undefined
  }
}

function readIPv6(address: string): bigint | undefined {
  const short = shortenIPv6(address)
  if (short === undefined) return undefined
  const [start, end] = short.split('::').map((half) => (half ? half.split(':') : []))
  const zeros = end ? Array(8 - start.length - end.length).fill('0') : []
  return BigInt('0x' + [...start, ...zeros, ...(end ?? [])].map((group) => group.padStart(4, '0')).join(''))
}

function formatIPv6(value: bigint): string {
  const groups = value.toString(16).padStart(32, '0').match(/.{4}/g)!
  return shortenIPv6(groups.join(':'))!
}

export function describeSize({ addressCount }: Prefix): string {
  if (addressCount > 1n << 32n) return 'more than 4 billion addresses'
  return addressCount === 1n ? '1 address' : `${addressCount.toLocaleString('en')} addresses`
}
