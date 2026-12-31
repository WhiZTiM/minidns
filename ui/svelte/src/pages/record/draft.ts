import type { Answer, LocalName, NameBody, RecordType } from '../../api/zones'
import { readPrefix } from '../../dns/addresses'
import type { Client, KnownClients } from '../../dns/clients'
import { getFullNameError, isFullName, readName } from '../local-dns/names'

export type AnswerKind = 'addresses' | 'alias' | 'forward' | 'nxdomain' | 'nodata'

export interface DraftAnswer {
  id: number
  // Not used for the last answer, which is for everyone else.
  clients: Client[]
  hasUnchosenClient?: boolean
  kind: AnswerKind
  // As typed. Both are kept when another kind is chosen.
  addresses: string
  alias: string
}

export type OtherType = 'TXT' | 'MX' | 'SRV'

export interface OtherRecord {
  id: number
  type: OtherType
  // The text, or the name of the server.
  value: string
  priority: string
  port: string
  weight: string
}

// A name while it is edited. All its records are decided together.
export interface Draft {
  // In seconds. Empty for the time of the zone.
  ttl: string
  // The last one is for everyone else.
  answers: DraftAnswer[]
  // Given to every client that gets addresses.
  others: OtherRecord[]
}

const otherTypes: OtherType[] = ['TXT', 'MX', 'SRV']

let lastId = 0

export function makeAnswer(): DraftAnswer {
  return { id: ++lastId, clients: [], kind: 'addresses', addresses: '', alias: '' }
}

export function makeOther(type: OtherType): OtherRecord {
  return { id: ++lastId, type, value: '', priority: type === 'MX' ? '10' : '0', port: '', weight: '0' }
}

export function makeDraft(): Draft {
  return { ttl: '', answers: [makeAnswer()], others: [] }
}

export function readDraft(saved: LocalName, known: KnownClients): Draft {
  const withOthers = saved.answers.findLast(({ records }) => otherTypes.some((type) => records?.[type]))?.records ?? {}
  return {
    ttl: saved.ttl === undefined ? '' : String(saved.ttl),
    answers: saved.answers.map((answer) => readAnswer(answer, known)),
    others: otherTypes.flatMap((type) => (withOthers[type] ?? []).map((value) => readOther(type, value))),
  }
}

// hasDifferentOthers says whether the answers differ in the records that a draft has once for all of them.
export function hasDifferentOthers({ answers }: LocalName): boolean {
  const withAddresses = answers.filter(({ action, records }) => !action && !records?.CNAME)
  const texts = withAddresses.map(({ records }) =>
    JSON.stringify(otherTypes.map((type) => records?.[type]?.toSorted() ?? [])),
  )
  return new Set(texts).size > 1
}

export function readAnswer({ clients = [], action, records = {} }: Answer, known: KnownClients): DraftAnswer {
  const alias = records.CNAME?.[0] ?? ''
  return {
    ...makeAnswer(),
    clients: clients.map((client) => readClient(client, known)),
    kind: action ?? (alias ? 'alias' : 'addresses'),
    addresses: [...(records.A ?? []), ...(records.AAAA ?? [])].join(', '),
    alias,
  }
}

function readClient(client: string, known: KnownClients): Client {
  const group = known.groups.find(({ id }) => id === client)
  if (group) return { kind: 'group', id: group.id, name: group.name }
  return { kind: 'address', prefix: client, name: known.devices.find(({ address }) => address === client)?.name }
}

function readOther(type: OtherType, text: string): OtherRecord {
  const other = makeOther(type)
  if (type === 'TXT') return { ...other, value: text }
  const parts = text.split(' ')
  if (type === 'MX') return { ...other, priority: parts[0], value: parts[1] }
  return { ...other, priority: parts[0], weight: parts[1], port: parts[2], value: parts[3] }
}

export function makeBody({ ttl, answers, others }: Draft): NameBody {
  const newGroups = answers.flatMap(({ clients }) => clients.filter((client) => client.kind === 'new group'))
  return {
    ttl: ttl ? Number(ttl) : undefined,
    answers: answers.map((answer, index) => ({
      clients: index < answers.length - 1 ? answer.clients.map(getClientKey) : undefined,
      ...makeOutcome(answer, others),
    })),
    newClientGroups:
      newGroups.length > 0
        ? Object.fromEntries(
            newGroups.map((group) => [getClientKey(group), { name: group.name, prefixes: group.prefixes }]),
          )
        : undefined,
  }
}

function getClientKey(client: Client): string {
  if (client.kind === 'group') return client.id
  if (client.kind === 'address') return client.prefix
  return client.name.toLowerCase().replaceAll(/\s+/g, '-')
}

// What an answer gives, without who gets it.
export function makeOutcome({ kind, addresses, alias }: DraftAnswer, others: OtherRecord[]): Answer {
  if (kind === 'alias') return { records: alias.trim() ? { CNAME: [readName(alias)] } : {} }
  if (kind !== 'addresses') return { action: kind }
  const texts = [...new Set(split(addresses).map((part) => readPrefix(part)?.text ?? part))]
  const lists: [RecordType, string[]][] = [
    ['A', texts.filter((text) => !text.includes(':'))],
    ['AAAA', texts.filter((text) => text.includes(':'))],
    ...otherTypes.map((type): [RecordType, string[]] => [
      type,
      others.filter((other) => other.type === type).map(formatOther),
    ]),
  ]
  return { records: Object.fromEntries(lists.filter(([, values]) => values.length > 0)) }
}

function formatOther({ type, value, priority, weight, port }: OtherRecord): string {
  if (type === 'TXT') return value
  return type === 'MX' ? `${priority} ${readName(value)}` : `${priority} ${weight} ${port} ${readName(value)}`
}

// "Points to" takes addresses or one name, and says by itself which of them it is.
export function setPointsTo(answer: DraftAnswer, typed: string) {
  const parts = split(typed)
  const isAlias = parts.length === 1 && looksLikeName(parts[0])
  answer.kind = isAlias ? 'alias' : 'addresses'
  answer.alias = isAlias ? typed : ''
  answer.addresses = isAlias ? '' : typed
}

export function getPointsTo(answer: DraftAnswer): string {
  return answer.kind === 'alias' ? answer.alias : answer.addresses
}

function split(text: string): string[] {
  return text.split(/[\s,;]+/).filter(Boolean)
}

function looksLikeName(text: string): boolean {
  return /[a-z]/i.test(text) && !text.includes(':')
}

export function getClientsError({ clients, hasUnchosenClient }: DraftAnswer): string | undefined {
  if (hasUnchosenClient) return 'Choose the client from the list, or remove what you typed.'
  return clients.length === 0 ? 'Add at least one client, or remove this answer.' : undefined
}

export function getValueError({ kind, addresses, alias }: DraftAnswer, others: OtherRecord[]): string | undefined {
  if (kind === 'alias') return getFullNameError(readName(alias))
  if (kind !== 'addresses') return undefined
  const parts = split(addresses)
  if (parts.length === 0) return others.length > 0 ? undefined : 'Give an address, such as 192.0.2.10.'
  const names = parts.filter(looksLikeName)
  if (names.length > 1 && names.length === parts.length) return 'An alias points to one name only.'
  if (parts.length === 1 && names.length === 1) return `“${names[0]}” is a name. For an alias, choose “Another name”.`
  if (names.length > 0) return 'An alias cannot be combined with addresses. Give addresses, or one other name.'
  const wrong = parts.find((part) => readPrefix(part)?.addressCount !== 1n)
  return wrong && `“${wrong}” is not an address.`
}

export function getOtherErrors({ type, value, priority, port, weight }: OtherRecord) {
  const numberError = (text: string) =>
    /^\d{1,5}$/.test(text) && Number(text) <= 65535 ? undefined : 'A number up to 65535.'
  if (type === 'TXT') return { value: value ? undefined : 'Give the text.' }
  return {
    value: isFullName(readName(value)) ? undefined : 'Give the full name of the server.',
    priority: numberError(priority),
    port: type === 'SRV' ? numberError(port) : undefined,
    weight: type === 'SRV' ? numberError(weight) : undefined,
  }
}

// Other records are only given together with addresses, or on their own.
export function getOthersError({ answers, others }: Draft): string | undefined {
  if (others.length === 0 || answers.some((answer) => answer.kind === 'addresses')) return undefined
  return 'Nobody would get these records. An alias or an action takes the place of every record.'
}

export function hasAnswerError(draft: Draft, answer: DraftAnswer): boolean {
  const isLast = answer === draft.answers.at(-1)
  return Boolean((!isLast && getClientsError(answer)) || getValueError(answer, draft.others))
}

export function hasOthersError(draft: Draft): boolean {
  const hasWrongField = draft.others.some((other) => Object.values(getOtherErrors(other)).some(Boolean))
  return hasWrongField || Boolean(getOthersError(draft))
}

export function describeClients({ clients }: DraftAnswer): string {
  return clients.map((client) => (client.kind === 'address' ? (client.name ?? client.prefix) : client.name)).join(', ')
}
