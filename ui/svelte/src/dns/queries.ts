import type { MarkKind } from '../ui/Mark.svelte'

// The answer of the API to "why?".
export interface ExplainedQuery {
  name: string
  client: { address: string; name?: string; groups: string[] }
  decidedBy: 'local name' | 'decision by hand' | 'blocklist' | 'upstream'
  // The answers of the local name in their order. The first one that fits the client is used.
  localName?: { zone: string; answers: { clients: string; answer: string }[]; used: number }
  byHand?: { decision: 'allow' | 'block'; clients: string; decidedBy: string }
  lists: { name: string; entry: string; coversSubdomains: boolean }[]
  // "Answered by Resolver A in 19 ms". Left out if upstream was not asked.
  upstream?: string
}

export const stepTitles = ['Client', 'Local names', 'Allowed and blocked', 'Blocklists', 'Upstream']

export function getDecidingStep(query: ExplainedQuery): number {
  return { 'local name': 2, 'decision by hand': 3, blocklist: 4, upstream: 5 }[query.decidedBy]
}

export function summarize(query: ExplainedQuery): { kind?: MarkKind; title: string; sentence: string } {
  const client = query.client.name ?? query.client.address
  const notThere = 'so minidns answered that it does not exist (NXDOMAIN)'
  if (query.decidedBy === 'blocklist') {
    const names = new Intl.ListFormat('en-GB').format(query.lists.map((list) => list.name))
    const subject = query.lists.length === 1 ? `The list ${names} contains` : `The lists ${names} contain`
    return { kind: 'blocked', title: `Blocked for ${client}.`, sentence: `${subject} this name, ${notThere}.` }
  }
  if (query.byHand?.decision === 'block') {
    return { kind: 'blocked', title: `Blocked for ${client}.`, sentence: `The name was blocked by hand, ${notThere}.` }
  }
  if (query.byHand) {
    const sentence = 'The name was allowed by hand, so no blocklist was asked.'
    return { kind: 'ok', title: `Allowed for ${client}.`, sentence }
  }
  if (query.localName) {
    const { zone, answers, used } = query.localName
    const sentence = `The zone ${zone} has this name: ${answers[used].answer}.`
    return { title: `${client} got a local answer.`, sentence }
  }
  return { title: 'Answered by upstream.', sentence: 'No local name and no list covers this name.' }
}
