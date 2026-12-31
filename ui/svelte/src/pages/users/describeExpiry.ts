import type { Token } from '../../api/users'

const day = new Intl.DateTimeFormat('en-GB', { dateStyle: 'long' })

export function describeExpiry({ expiresAt }: Token) {
  return expiresAt ? day.format(expiresAt) : 'Never'
}
