<!-- The first tab. -->
<script lang="ts">
  import type { Resolver, UpstreamGroup, Upstreams } from '../../api/upstreams'
  import { nameClients, protocolNames } from '../../dns/upstreams'
  import { formatNames } from '../../format'
  import { getFrame } from '../../frame'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import { describeNodes, describeStrategy, findCutOff, getMainView, summarizeResolvers } from './describe'

  interface Props {
    // Undefined while they load.
    upstreams?: Upstreams
    canChange: boolean
    now: number
  }
  let { upstreams, canChange, now }: Props = $props()

  interface TableGroup {
    title: string
    rows: Resolver[]
    group: UpstreamGroup
  }

  const frame = getFrame()

  const groups = $derived(upstreams?.groups)
  const onlyGroup = $derived(groups?.length === 1 ? groups[0] : undefined)
  const tableGroups = $derived(groups?.map((group) => ({ title: group.name, rows: group.resolvers, group })))
  const summary = $derived(groups && summarizeResolvers(groups))
  const secondsLeft = $derived(upstreams?.watching ? Math.ceil((upstreams.watching.until - now) / 1000) : 0)
  const columns = $derived<Column<Resolver>[]>([
    { title: 'Resolver', text: (resolver) => resolver.name, width: 17, phone: 'title' },
    { title: 'Address', kind: 'name', text: (resolver) => resolver.address, width: 30.4, phone: 'third' },
    { title: 'Asked with', text: (resolver) => protocolNames[resolver.protocol], width: 18.3, phone: 'more' },
    { title: getStateTitle(), cell: resolverState, width: 21.5, phone: 'second', opened: caveat },
    { title: 'Answers in', kind: 'number', text: describeTime, phone: 'title-end' },
  ])

  function getStateTitle() {
    const [resolver] = groups?.flatMap((group) => group.resolvers) ?? []
    return resolver && frame.cluster.nodes.length > 1 ? `State on ${getMainView(resolver).node}` : 'State'
  }

  function describeTime(resolver: Resolver) {
    const view = getMainView(resolver)
    return view.state === 'answering' ? `${view.tookMs} ms` : ''
  }

  function describeOthers(resolver: Resolver) {
    const others = groups!.find(({ id }) => id === resolver.groupId)!.resolvers.filter((other) => other !== resolver)
    if (others.length === 0) return 'The names of this group are not answered there.'
    return `It asks ${formatNames(others.map((other) => other.name))} instead.`
  }
</script>

{#snippet resolverState(resolver: Resolver)}
  {const view = $derived(getMainView(resolver))}
  {const cutOff = $derived(findCutOff(resolver).map(({ node }) => node))}
  {#if cutOff.length > 0}
    <Status kind="warn"><strong>Not on {cutOff.join(', ')}</strong></Status>
  {:else if view.state === 'answering'}
    <Status kind="ok">Answering</Status>
  {:else if view.state === 'silent'}
    <Status kind="bad">No answer, {view.minutes} min</Status>
  {:else}
    <span class="caption">Not known</span>
  {/if}
{/snippet}

{#snippet caveat(resolver: Resolver)}
  <p class="under-words small secondary">
    {formatNames(findCutOff(resolver).map(({ node }) => node))} cannot reach {resolver.name}. {describeOthers(resolver)}
  </p>
{/snippet}

{#snippet groupNote({ group }: TableGroup)}
  {const rules = $derived(upstreams!.rules.filter((rule) => rule.groupId === group.id))}
  <span class="secondary">
    {#if group.id === upstreams!.defaultId}
      Every name that no rule sends elsewhere.
    {:else if rules.length === 0}
      No rule sends names here yet.
      {#if canChange && group.resolvers.length > 0}<a href="/upstreams/rules/add?group={group.id}">Add a rule</a>{/if}
    {:else if rules.length > 1}
      Chosen by <a href="/upstreams/rules">{rules.length} rules</a>.
    {:else}
      {const [rule] = $derived(rules)}
      {#if rule.domain}Names in <code>{rule.domain}</code>{:else}Every name{/if}
      {#if rule.clients.length > 0}that {nameClients(rule.clients)} ask for{/if}
      by <a href="/upstreams/rules/{rule.id}">1 rule</a>.
    {/if}
    {#if group.resolvers.length === 0}
      No resolver yet.
      {#if canChange}<a href="/upstreams/resolvers/add?group={group.id}">Add one</a>{/if}
    {:else}
      {describeStrategy(group)}
    {/if}
  </span>
{/snippet}

{#snippet footer()}
  {#if !onlyGroup}
    <p>To see which group a name would go to, <a href="/lookup">check it in Lookup</a>.</p>
  {:else if canChange}
    <p>
      To send some names, or everything that some clients ask for, to other resolvers,
      <a href="/upstreams/groups/add">add a second group</a>.
    </p>
  {/if}
{/snippet}

<div class="stack">
  {#if upstreams?.watching && secondsLeft > 0}
    <Verdict kind="ok" title="Saved. Watching DNS for 60 seconds.">
      {upstreams.watching.change} If DNS stops working on a node in the next {secondsLeft} seconds, minidns undoes this
      by itself. <a href="/cluster/health">Watch the checks</a>
    </Verdict>
  {:else if summary}
    <Verdict kind={summary.kind} title={summary.title}>
      {summary.sentence}
      {#if onlyGroup}
        {describeStrategy(onlyGroup)}
        {#if canChange}<a href="/upstreams/groups/{onlyGroup.id}">Change how they are asked</a>{/if}
      {:else}
        {describeNodes(groups!)} <a href="/cluster/health">Open health</a>
      {/if}
    </Verdict>
  {/if}
  <Table
    label="Resolvers"
    {columns}
    {...onlyGroup
      ? { rows: onlyGroup.resolvers }
      : {
          groups: tableGroups,
          groupNote,
          groupLink: ({ group }: TableGroup) =>
            canChange ? { text: 'Edit group', href: `/upstreams/groups/${group.id}` } : undefined,
        }}
    getKey={(resolver) => resolver.id}
    detailHref={(resolver) => `/upstreams/resolvers/${resolver.id}`}
    canOpen={(resolver) => findCutOff(resolver).length > 0}
    footer={groups && footer}
  />
</div>
