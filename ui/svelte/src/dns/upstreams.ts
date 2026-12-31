import { formatNames } from '../format'
import { readPrefix } from './addresses'
import { getClientChip, type Client } from './clients'

export type Protocol = 'plain' | 'tls' | 'https'

export const protocolNames: Record<Protocol, string> = {
  plain: 'Plain DNS',
  tls: 'DNS over TLS',
  https: 'DNS over HTTPS',
}

// readHost returns the part of a resolver's address that says which machine it is.
function readHost(address: string) {
  const host = address.trim().replace(/^https:\/\//, '').replace(/\/.*/, '')
  return host.replace(/^\[(.*)\](:\d+)?$/, '$1').replace(/^([^:]+):\d+$/, '$1')
}

// readHostName returns the host name in the address of a resolver, if it has one. minidns cannot ask itself for it.
export function readHostName(address: string): string | undefined {
  const host = readHost(address)
  return /^([a-z0-9-]+\.)+[a-z0-9-]*[a-z][a-z0-9-]*$/i.test(host) ? host : undefined
}

export function hasIPAddress(address: string) {
  return readPrefix(readHost(address))?.addressCount === 1n
}

export function nameClients(clients: Client[]) {
  return formatNames(clients.map((client) => getClientChip(client).text))
}

// nameRule is what a routing rule is called: "Kids to Family filter".
export function nameRule({ domain, clients }: { domain: string; clients: Client[] }, group: string) {
  const who = clients.length > 0 ? nameClients(clients) : ''
  return `${[who, domain].filter(Boolean).join(', ')} to ${group}`
}
