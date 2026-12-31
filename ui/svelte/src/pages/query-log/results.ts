import type { Query } from '../../api/querylog'
import type { MarkKind } from '../../ui/Mark.svelte'
import { periods, type Period } from './periods'

// What the filter calls the results, in its order.
export const resultNames = {
  blocked: 'Blocked',
  allowed: 'Allowed by hand',
  local: 'Local name',
  cache: 'From cache',
  upstream: 'Asked upstream',
  failed: 'No answer',
}

// How a list with such a result alone is called.
const queriesWith = {
  blocked: 'blocked queries',
  allowed: 'queries that were allowed by hand',
  local: 'queries for local names',
  cache: 'queries answered from cache',
  upstream: 'queries that went upstream',
  failed: 'queries without an answer',
}

export type ResultName = keyof typeof resultNames

// "No blocked queries from Living room TV in the last hour."
export function describeNothing({ result, list, client, name, since }: Record<string, string | undefined>) {
  const parts = [
    result ? queriesWith[result as ResultName] : 'queries',
    list && `blocked by ${list}`,
    client && `from ${client}`,
    name && `for names with “${name}”`,
    since && `in the ${periods[since as Period].text.toLowerCase()}`,
  ]
  return `No ${parts.filter(Boolean).join(' ')}.`
}

export function describeResult({ result, by, isAllowed }: Query): { kind?: MarkKind; text: string } {
  if (result === 'blocked') return { kind: 'blocked', text: by ? `Blocked by ${by}` : 'Blocked by hand' }
  if (result === 'failed') return { kind: 'bad', text: 'No answer from upstream' }
  if (result === 'local') return { text: 'Local name' }
  const source = result === 'cache' ? 'from cache' : `by ${by}`
  return { text: isAllowed ? `Allowed, answered ${source}` : `Answered ${source}` }
}
