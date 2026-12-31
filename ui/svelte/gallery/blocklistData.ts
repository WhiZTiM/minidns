import type { Client } from '../src/dns/clients'

export interface Blocklist {
  id: string
  name: string
  address: string
  // Nobody means everyone.
  clients: Client[]
  updated: string
  isOld?: boolean
  isOn: boolean
  isUpdatedDaily: boolean
  names: number
  // That are on another list too.
  sharedNames: number
  blocked: number
}

const common = { clients: [], isOn: true, isUpdatedDaily: true }

export const exampleBlocklists: Blocklist[] = [
  {
    ...common,
    id: 'ads',
    name: 'Ads',
    address: 'https://lists.example.com/ads.txt',
    updated: 'Updated 3 hours ago',
    names: 182_040,
    sharedNames: 21460,
    blocked: 5480,
  },
  {
    ...common,
    id: 'trackers',
    name: 'Trackers',
    address: 'https://lists.example.org/trackers.txt',
    updated: 'Last updated 9 days ago',
    isOld: true,
    names: 61_900,
    sharedNames: 9130,
    blocked: 3190,
  },
  {
    ...common,
    id: 'tv',
    name: 'TV telemetry',
    address: 'https://lists.example.org/tv.txt',
    clients: [{ kind: 'group', id: 'tvs', name: 'TVs' }],
    updated: 'Updated 3 hours ago',
    names: 4120,
    sharedNames: 38,
    blocked: 388,
  },
  {
    ...common,
    id: 'malware',
    name: 'Malware',
    address: 'https://lists.example.net/malware.txt',
    updated: 'Updated yesterday',
    names: 28_300,
    sharedNames: 3110,
    blocked: 56,
  },
  {
    ...common,
    id: 'social',
    name: 'Social media',
    address: 'https://lists.example.net/social.txt',
    clients: [{ kind: 'group', id: 'kids', name: 'Kids' }],
    updated: 'Updated yesterday',
    isOn: false,
    names: 1960,
    sharedNames: 12,
    blocked: 0,
  },
]
