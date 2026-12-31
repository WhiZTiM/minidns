import type { Blocklist } from '../../api/blocklists'
import { getClientChip } from '../../dns/clients'
import { formatAge, formatCount } from '../../format'

export function describeClients({ appliesTo, clients }: Blocklist): string {
  const names = nameClients(clients)
  if (appliesTo === 'everyone') return 'Everyone'
  return appliesTo === 'only' ? `Only ${names}` : `Everyone except ${names}`
}

// Where no title stands above it.
export function describeForClients({ appliesTo, clients }: Blocklist): string {
  const names = nameClients(clients)
  if (appliesTo === 'everyone') return 'For everyone'
  return appliesTo === 'only' ? `Only for ${names}` : `For everyone except ${names}`
}

function nameClients(clients: Blocklist['clients']) {
  return clients.map((client) => getClientChip(client).text).join(', ')
}

// summarizeLists is the sentence under "3 of 4 lists are up to date".
export function summarizeLists(lists: Blocklist[]): string {
  const sentences = lists.filter((list) => list.isOn).flatMap(describeTrouble)
  const off = lists.filter((list) => !list.isOn).map((list) => list.name)
  if (off.length === 1) sentences.push(`One more list, ${off[0]}, is turned off.`)
  if (off.length > 1) sentences.push(`${off.length} more lists are turned off.`)
  return sentences.join(' ')
}

function describeTrouble({ name, fetching, problem, updatedAt }: Blocklist): string[] {
  if (fetching) return [`${name} is being ${updatedAt ? 'updated' : 'fetched'}.`]
  if (!problem) return []
  if (problem.kind === 'shrunk') {
    return [`The new version of ${name} was not used, because it is much smaller than the old one.`]
  }
  if (!updatedAt) return [`${name} could not be fetched, and blocks nothing yet.`]
  return [`${name} was last updated ${formatAge(updatedAt)}, and blocks with the copy it has.`]
}

// hasProblem says whether the last update failed. That of a list that is off or being fetched does not matter.
export function hasProblem({ isOn, fetching, problem }: Blocklist): boolean {
  return isOn && !fetching && problem !== undefined
}

export function describeProblem({ address, problem, names, updatedAt }: Blocklist): string {
  if (problem?.kind === 'shrunk') {
    const sizes = `It has ${formatCount(problem.names)} names; the version in use has ${formatCount(names)}.`
    return `${sizes} A list that shrinks this much is usually broken, so minidns kept the old one.`
  }
  const isPage = problem?.kind === 'web page'
  const reason = isPage ? 'Its address leads to a web page.' : `${new URL(address).host} cannot be found.`
  const copy = updatedAt ? 'The old copy stays in use.' : 'Nothing is blocked by it yet.'
  return `${reason} ${copy}`
}
