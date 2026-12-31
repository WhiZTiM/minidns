import type { NodeView, Resolver, RoutingRule, Strategy, UpstreamGroup } from '../../api/upstreams'
import { nameClients } from '../../dns/upstreams'
import { formatMinutes, formatNames } from '../../format'
import type { MarkKind } from '../../ui/Mark.svelte'

export const strategies: { value: Strategy; text: string; hint: string }[] = [
  { value: 'fastest', text: 'The fastest one', hint: 'The others are tried now and then, to see which is fastest.' },
  { value: 'failover', text: 'The first one that answers', hint: 'In the order below.' },
  { value: 'race', text: 'Two at once', hint: 'The first answer counts. Twice as many queries leave your network.' },
  { value: 'rotate', text: 'Each in turn', hint: 'No resolver sees every name.' },
]

export function describeStrategy({ strategy, resolvers }: UpstreamGroup): string {
  if (resolvers.length < 2) return ''
  const [first, second] = resolvers.map((resolver) => resolver.name)
  const next = resolvers.length === 2 ? second : 'the next one'
  return {
    failover: `minidns asks ${first} first, and ${next} when it does not answer.`,
    fastest: 'minidns asks the one that answers fastest.',
    race: 'minidns asks two at once, and uses the first answer.',
    rotate: 'minidns asks each in turn.',
  }[strategy]
}

// getMainView is what the table says about a resolver: what the primary sees, or else the first node that answers.
export function getMainView({ seenBy }: Resolver): NodeView {
  return seenBy.find((view) => view.state !== 'unknown') ?? seenBy[0]
}

function isAnswering(resolver: Resolver) {
  return getMainView(resolver).state === 'answering'
}

// findCutOff returns the nodes that do not get an answer from a resolver, though the main one does.
export function findCutOff(resolver: Resolver) {
  if (!isAnswering(resolver)) return []
  return resolver.seenBy.flatMap((view) => (view.state === 'silent' ? [view] : []))
}

interface Summary {
  kind: MarkKind
  title: string
  sentence: string
}

// summarizeResolvers is what stands above the table. The most serious state comes first.
export function summarizeResolvers(groups: UpstreamGroup[]): Summary {
  const all = groups.flatMap((group) => group.resolvers)
  const silent = all.filter((resolver) => !isAnswering(resolver))
  if (silent.length > 0) {
    const down = groups.filter(({ resolvers }) => resolvers.length > 0 && !resolvers.some(isAnswering))
    const lost = `Names that go to ${formatNames(down.map((group) => group.name))} are not answered.`
    return {
      kind: down.length > 0 ? 'bad' : 'warn',
      title: all.length === 1 ? 'The resolver does not answer.' : describeCount(all.length - silent.length, all.length),
      sentence: `${silent.map(describeSilence).join(' ')} ${down.length > 0 ? lost : 'Names are still answered.'}`,
    }
  }
  const cutOff = all.flatMap((resolver) => findCutOff(resolver).map((view) => ({ ...view, resolver: resolver.name })))
  if (cutOff.length > 0) {
    const nodes = formatNames([...new Set(cutOff.map(({ node }) => node))])
    const count = new Set(cutOff.map(({ resolver }) => resolver)).size
    const sentences = cutOff.map(
      ({ node, resolver, minutes }) => `${node} has had no answer from ${resolver} for ${formatMinutes(minutes)}.`,
    )
    return {
      kind: 'warn',
      title: `${describeAll(all.length, 'answer')} ${nodes} cannot reach ${count === 1 ? 'one' : count} of them.`,
      sentence: sentences.join(' '),
    }
  }
  return { kind: 'ok', title: describeAll(all.length, 'are answering'), sentence: '' }
}

// describeNodes says whose view it is.
export function describeNodes(groups: UpstreamGroup[]): string {
  const views = groups.flatMap((group) => group.resolvers)[0]?.seenBy ?? []
  if (views.length < 2) return ''
  const known = views.filter((view) => view.state !== 'unknown').map(({ node }) => node)
  const unknown = views.flatMap((view) => (view.state === 'unknown' ? [view] : []))
  const silence = unknown.map(
    ({ node, minutes }) => ` ${node} has not answered for ${formatMinutes(minutes)}, so what it sees is not known.`,
  )
  return `This is what ${formatNames(known)} ${known.length === 1 ? 'sees' : 'see'}.${silence.join('')}`
}

function describeCount(answering: number, all: number) {
  return `${answering === 0 ? 'None' : answering} of ${all} resolvers ${answering === 1 ? 'is' : 'are'} answering.`
}

function describeAll(count: number, verb: string) {
  if (count === 1) return 'The resolver is answering.'
  return `${count === 2 ? 'Both' : `All ${count}`} resolvers ${verb}.`
}

function describeSilence(resolver: Resolver) {
  const view = getMainView(resolver)
  return view.state === 'silent' ? `${resolver.name} has not answered for ${formatMinutes(view.minutes)}.` : ''
}

// describeRule says in words what a rule does, also while it is being made.
export function describeRule({ domain, clients }: Pick<RoutingRule, 'domain' | 'clients'>, group: string): string {
  const who = nameClients(clients)
  if (!domain && !who) return 'Choose a domain, or who asks.'
  if (!domain) return `Every name that ${who} ask for goes to ${group}, unless a rule with a domain fits.`
  return `${domain} and every name below it go to ${group}${who ? ` when ${who} ask for them` : ', for everyone'}.`
}
