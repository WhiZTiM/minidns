import { expect, test } from '@playwright/test'
import { describeSize, readPrefix } from '../src/dns/addresses'

test('addresses and ranges are written in the usual way', () => {
  const expected = {
    '192.0.2.5': '192.0.2.5',
    ' 192.0.2.5/32 ': '192.0.2.5',
    '192.0.2.140/26': '192.0.2.128/26',
    '0.0.0.0/0': '0.0.0.0/0',
    '2001:DB8:0:0::1': '2001:db8::1',
    '2001:db8::ffff/64': '2001:db8::/64',
    '::1': '::1',
    '::/0': '::/0',
  }
  for (const [typed, text] of Object.entries(expected)) expect(readPrefix(typed)?.text, typed).toBe(text)
})

test('anything else is refused', () => {
  const wrong = ['', 'tv', '192.0.2', '192.0.2.256', '192.0.2.010', '192.0.2.1/33', '192.0.2.1/', '1.2.3.4.5', '::1::']
  wrong.push('2001:db8::/129', '2001:db8', ':::', 'fe80::1%en0', '::1]/x', '1'.repeat(100_000), ':'.repeat(49))
  for (const typed of wrong) expect(readPrefix(typed), typed.slice(0, 50)).toBeUndefined()
})

test('the size of a range is said in words', () => {
  expect(describeSize(readPrefix('192.0.2.5')!)).toBe('1 address')
  expect(describeSize(readPrefix('192.0.2.0/24')!)).toBe('256 addresses')
  expect(describeSize(readPrefix('2001:db8::/64')!)).toBe('more than 4 billion addresses')
})
