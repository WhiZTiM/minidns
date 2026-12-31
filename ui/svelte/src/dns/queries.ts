import type { Query } from '../api/querylog'
import { formatCount, formatNames } from '../format'
import type { MarkKind } from '../ui/Mark.svelte'

// The answer of the API to "why?".
export interface ExplainedQuery {
  name: string
  client: { address: string; name?: string; groups: { id: string; name: string }[] }
  decidedBy: 'local name' | 'decision by hand' | 'blocklist' | 'upstream'
  localName?: ExplainedLocalName
  byHand?: { decision: 'allow' | 'block'; clients: string; decidedBy: string }
  lists: { id: string; name: string; entry: string; coversSubdomains: boolean }[]
  // Left out if it is not reached.
  upstream?: {
    group: string
    // The routing rule that chose the group. Left out for the default.
    rule?: { id: string; name: string }
    resolvers: string[]
    // Left out if nothing was sent, as the answer was in the cache or nobody asked for it.
    answer?: { resolver: string; tookMs: number; values: string[] }
    isFromCache?: boolean
    // How long minidns waited for nothing.
    failedAfterMs?: number
  }
}

export interface ExplainedLocalName {
  zone: string
  // In their order. Without values the name does not exist.
  answers: { clients: string; values: string[] }[]
  // The first one that fits the client.
  used: number
}

export const stepTitles = ['Client', 'Local names', 'Allowed and blocked', 'Blocklists', 'Upstream']

const ordinals = ['first', 'second', 'third', 'fourth', 'fifth', 'sixth', 'seventh', 'eighth', 'ninth', 'tenth']

export function getDecidingStep(query: ExplainedQuery): number {
  return { 'local name': 2, 'decision by hand': 3, blocklist: 4, upstream: 5 }[query.decidedBy]
}

export function describeValues(values: string[]): string {
  return values.length > 0 ? values.join(', ') : 'the name does not exist'
}

interface Summary {
  kind?: MarkKind
  title: string
  sentence: string
}

// summarize says what happened to a query of the past, or with `isNow` what would happen to it.
export function summarize(query: ExplainedQuery, isNow?: boolean): Summary {
  const client = query.client.name ?? query.client.address
  const notThere = `so minidns ${isNow ? 'answers' : 'answered'} that it does not exist (NXDOMAIN)`
  if (query.decidedBy === 'blocklist') {
    const names = formatNames(query.lists.map((list) => list.name))
    const subject = query.lists.length === 1 ? `The list ${names} contains` : `The lists ${names} contain`
    return { kind: 'blocked', title: `Blocked for ${client}.`, sentence: `${subject} this name, ${notThere}.` }
  }
  if (query.byHand?.decision === 'block') {
    return { kind: 'blocked', title: `Blocked for ${client}.`, sentence: `The name was blocked by hand, ${notThere}.` }
  }
  if (query.byHand) {
    const sentence = `The name was allowed by hand, so no blocklist ${isNow ? 'is' : 'was'} asked.`
    return { kind: 'ok', title: `Allowed for ${client}.`, sentence }
  }
  if (query.localName) return summarizeLocalName(query, query.localName)

  const reason = 'No local name and no list covers this name.'
  const { group, rule, answer, isFromCache, failedAfterMs } = query.upstream!
  if (failedAfterMs) {
    const time = `${formatCount(failedAfterMs)} ms`
    return { kind: 'bad', title: 'Upstream did not answer.', sentence: `minidns gave up after ${time} (SERVFAIL).` }
  }
  if (isFromCache) return { title: 'Answered from the cache.', sentence: `${reason} minidns knew the answer already.` }
  if (!isNow) return { title: 'Answered by upstream.', sentence: reason }
  if (answer) {
    const sentence = `${reason} ${answer.resolver} answered in ${answer.tookMs} ms.`
    return { title: `${client} gets ${formatNames(answer.values)}.`, sentence }
  }
  const plan = `The group ${group} would be asked, ${rule ? `by the rule ${rule.name}` : 'because no routing rule fits'}.`
  const sentence = `${reason} ${plan} Nothing has been sent yet.`
  return { title: 'minidns would ask upstream.', sentence }
}

function summarizeLocalName({ client }: ExplainedQuery, { answers, used }: ExplainedLocalName) {
  const { clients, values } = answers[used]
  const isLast = used === answers.length - 1
  // An address without a name is told apart by the group that fits.
  const isGroup = !client.name && !isLast
  const who = client.name ?? (isLast ? client.address : clients)
  const isTold = `${who} ${isGroup ? 'are' : 'is'} told that this name does not exist.`
  const title = values.length > 0 ? `${who} ${isGroup ? 'get' : 'gets'} ${formatNames(values)}.` : isTold
  const start = values.length > 0 ? '' : 'minidns answers NXDOMAIN. '
  const place = isLast ? 'last' : ordinals[used]
  const count = answers.length > 1 ? `, with the ${place} of its ${answers.length} answers` : ''
  return { title, sentence: `${start}The local name decides this${count}.` }
}

export function describeResult({ result, by, isAllowed }: Query): { kind?: MarkKind; text: string } {
  if (result === 'blocked') return { kind: 'blocked', text: by ? `Blocked by ${by}` : 'Blocked by hand' }
  if (result === 'failed') return { kind: 'bad', text: 'No answer from upstream' }
  if (result === 'local') return { text: 'Local name' }
  const source = result === 'cache' ? 'from cache' : `by ${by}`
  return { text: isAllowed ? `Allowed, answered ${source}` : `Answered ${source}` }
}
