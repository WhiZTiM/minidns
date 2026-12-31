import { readPrefix } from '../dns/addresses'
import type { ExplainedQuery } from '../dns/queries'
import { formatAge } from '../format'
import { answerRead, ApiError } from './api'
import { findOnBlocklists } from './blocklists'
import { describeClient } from './clients'
import { findFilter } from './filters'
import { chooseUpstream } from './upstreams'
import { findLocalName } from './zones'

// Without a type it is about both kinds of address.
export type QueryType = 'A' | 'AAAA' | 'CNAME' | 'MX' | 'TXT'

export interface LookupQuestion {
  name: string
  // An address.
  client: string
  // The example answers are the same for every type and node.
  type?: QueryType
  node?: string
  // Asking sends the query to a server outside.
  askUpstream?: boolean
}

// lookUp says what a client gets for a name, and why.
export async function lookUp({ name, client, askUpstream }: LookupQuestion): Promise<ExplainedQuery> {
  if (!readPrefix(client)) {
    throw new ApiError('validation_failed', 'Not looked up.', { client: 'Type the address of a client.' })
  }
  return answerRead(explain(name.toLowerCase(), client, askUpstream))
}

export function explain(name: string, address: string, askUpstream?: boolean): ExplainedQuery {
  const client = describeClient(address)
  const groups = client.groups.map((group) => ({ id: group.id, name: group.name }))
  const common = { name, client: { ...client, groups }, lists: [] }

  const localName = findLocalName(name, client)
  if (localName) return { ...common, decidedBy: 'local name', localName }

  const filter = findFilter(name, client)
  const byHand = filter && {
    decision: filter.action,
    clients: filter.group?.name ?? 'everyone',
    decidedBy: `${filter.addedBy} ${formatAge(filter.addedAt)}`,
  }
  if (byHand?.decision === 'block') return { ...common, decidedBy: 'decision by hand', byHand }

  const lists = findOnBlocklists(name, client)
  if (!byHand && lists.length > 0) return { ...common, decidedBy: 'blocklist', lists }

  const chosen = chooseUpstream(name, client)
  const answer = { resolver: chosen.resolvers[0], tookMs: 19, values: ['198.51.100.7'] }
  const upstream = { ...chosen, answer: askUpstream ? answer : undefined }
  return { ...common, decidedBy: byHand ? 'decision by hand' : 'upstream', byHand, upstream }
}
