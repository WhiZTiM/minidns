import { getChoice, route } from '../../routing.svelte'
import { periods } from './periods'
import { resultNames } from './results'

// getConditions gives the filters in the address.
export function getConditions() {
  return {
    result: getChoice('result', resultNames),
    list: route.query.get('list') || undefined,
    client: route.query.get('client') || undefined,
    name: route.query.get('name') || undefined,
    since: getChoice('since', periods),
  }
}

export type Conditions = ReturnType<typeof getConditions>

// For setQuery, to clear them.
export const noConditions = {
  result: undefined,
  list: undefined,
  client: undefined,
  name: undefined,
  since: undefined,
}
