import { readPrefix } from '../dns/addresses'
import type { KnownClients } from '../dns/clients'
import { answerRead, exampleState } from './api'

const seenToday = [
  '192.0.2.21', '192.0.2.22', '192.0.2.31', '192.0.2.40', '192.0.2.66', '192.0.2.70', '192.0.2.71', '192.0.2.130',
  '192.0.2.131', '192.0.2.135', '192.0.2.140', '192.0.2.141', '2001:db8:0:2::15', '192.0.2.200', '192.0.2.201',
  '192.0.2.202',
]

export const known: KnownClients = {
  groups: [
    makeGroup('guests', 'Guests', ['192.0.2.128/26', '2001:db8:0:2::/64']),
    makeGroup('kids', 'Kids', ['192.0.2.64/26']),
    makeGroup('tvs', 'TVs', ['192.0.2.70', '192.0.2.71']),
    makeGroup('vpn', 'VPN', ['192.0.2.192/27']),
  ],
  devices: [
    { name: 'Office laptop', address: '192.0.2.22', lastSeen: '1 minute ago' },
    { name: 'Living room TV', address: '192.0.2.70', lastSeen: '2 minutes ago' },
    { name: 'Kitchen tablet', address: '192.0.2.31', lastSeen: '4 minutes ago' },
    { name: 'Bedroom TV', address: '192.0.2.71', lastSeen: '20 minutes ago' },
    { name: 'Phone', address: '192.0.2.40', lastSeen: '1 hour ago' },
    { address: '192.0.2.21', lastSeen: 'yesterday' },
  ],
}
if (exampleState === 'empty' || exampleState === 'fresh') known.groups = []
if (exampleState === 'fresh') known.devices = []

// getKnownClients returns what a person can choose clients from: the groups, and the devices seen lately.
export async function getKnownClients(): Promise<KnownClients> {
  return answerRead(known)
}

export function makeGroup(id: string, name: string, prefixes: string[]) {
  const isInGroup = (address: string) => prefixes.some((prefix) => isWithin(address, prefix))
  return { id, name, prefixes, deviceCount: seenToday.filter(isInGroup).length }
}

// addExampleGroups adds the groups that a write brings with it, by their keys. That write has waited already.
export function addExampleGroups(groups: Record<string, { name: string; prefixes: string[] }>) {
  const added = Object.entries(groups).map(([id, { name, prefixes }]) => makeGroup(id, name, prefixes))
  known.groups = [...known.groups, ...added]
}

// describeClient is what the server knows about an address.
export function describeClient(address: string) {
  return {
    address,
    name: known.devices.find((device) => device.address === address)?.name,
    groups: known.groups.filter((group) => group.prefixes.some((prefix) => isWithin(address, prefix))),
  }
}

// isWithin says whether all of an address or a range is in another one.
export function isWithin(inner: string, outer: string) {
  const [address, innerLength = '128'] = inner.split('/')
  const [, outerLength] = outer.split('/')
  if (!outerLength) return inner === outer
  return Number(innerLength) >= Number(outerLength) && readPrefix(`${address}/${outerLength}`)?.text === outer
}
