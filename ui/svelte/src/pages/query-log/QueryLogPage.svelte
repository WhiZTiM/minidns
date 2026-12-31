<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { getCluster } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { getQueryLog, type Query, type QueryFilter as LogPart } from '../../api/querylog'
  import { describeResult } from '../../dns/queries'
  import { formatCount, formatTime, formatTimeWithSeconds } from '../../format'
  import { closeTo, route, setQuery, withQuery } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Checkbox from '../../ui/Checkbox.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import Select from '../../ui/Select.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import { getConditions, noConditions, type Conditions } from './conditions'
  import { periods } from './periods'
  import QueryDrawer from './QueryDrawer.svelte'
  import QueryFilter from './QueryFilter.svelte'
  import { describeNothing } from './results'

  // The query whose drawer is open.
  let { id }: { id?: string } = $props()

  const columns: Column<Query>[] = [
    { title: 'Time', cell: time, width: 11.8, phone: 'title-end' },
    { title: 'Client', cell: client, width: 16.2, phone: 'second-end' },
    { title: 'Name', kind: 'name', text: (query) => query.name, width: 27.6, phone: 'title' },
    { title: 'Result', cell: result, width: 26.5, phone: 'second' },
    { title: 'Took', kind: 'number', cell: took, width: 11.5, phone: 'more' },
    { title: 'Why', kind: 'action', cell: why, phone: 'more' },
  ]

  // svelte-ignore state_referenced_locally
  let isLive = $state(!id)
  let older = $state.raw<Query[]>([])
  let hasOlder = $state<boolean>()
  let newCount = $state(0)

  const cluster = load(getCluster)
  const known = load(getKnownClients)
  const node = $derived.by(() => {
    const chosen = cluster.data?.nodes.find(({ name }) => name === route.query.get('node'))
    return chosen?.name ?? cluster.data?.primary ?? cluster.data?.servedBy
  })
  const conditions = $derived(getConditions())
  const clientName = $derived(
    known.data?.devices.find((device) => device.address === conditions.client)?.name ?? conditions.client,
  )
  const isFiltered = $derived(Object.values(conditions).some(Boolean))
  // Waits for the name of the node.
  const log = load(async () => (node ? read(node, conditions) : undefined))
  const queries = $derived(log.data && [...log.data.queries, ...older])

  // Other conditions start a new list.
  $effect(() => {
    void [conditions, node]
    older = []
    hasOlder = undefined
    newCount = 0
  })

  // Or the list would move away from under what is being read.
  $effect(() => {
    if (id) isLive = false
  })

  poll(2, async () => {
    if (isLive) return log.reload()
    const newest = log.data?.queries[0]
    if (!node || !newest) return
    const next = await read(node, conditions, { after: newest.time }).catch(() => undefined)
    if (next) newCount = next.queries.length
  })

  function read(node: string, { since, ...others }: Conditions, part: Partial<LogPart> = {}) {
    const start = since && Date.now() - periods[since].minutes * 60_000
    return getQueryLog({ after: start, ...others, ...part, node })
  }

  function stopWhenScrolled() {
    if (scrollY > 100) isLive = false
  }

  async function showNewest() {
    older = []
    hasOlder = undefined
    newCount = 0
    isLive = true
    scrollTo(0, 0)
    await log.reload()
  }

  async function loadOlder() {
    isLive = false
    const next = await read(node!, conditions, { before: queries!.at(-1)!.time }).catch(() => undefined)
    if (!next) return showToast({ text: 'The older queries could not be loaded.' })
    older = [...older, ...next.queries]
    hasOlder = next.hasOlder
  }
</script>

<svelte:window onscroll={stopWhenScrolled} />

{#snippet time(query: Query)}<span class="time secondary">{formatTimeWithSeconds(query.time)}</span>{/snippet}
{#snippet client(query: Query)}
  {#if query.client.name}{query.client.name}{:else}<code>{query.client.address}</code>{/if}
{/snippet}
{#snippet result(query: Query)}
  {const { kind, text } = $derived(describeResult(query))}
  <Status {kind}>{text}</Status>
{/snippet}
{#snippet took(query: Query)}{#if query.tookMs !== undefined}{formatCount(query.tookMs)} ms{/if}{/snippet}
{#snippet why(query: Query)}<a href={withQuery(`/query-log/${query.id}`)}>Why?</a>{/snippet}

{#snippet choice()}
  <Select
    label="Node"
    isCompact
    options={cluster.data!.nodes.map(({ name, silentMinutes }) => ({
      value: name,
      text: `On ${name}`,
      detail: silentMinutes === undefined ? undefined : 'Not answering',
    }))}
    bind:value={() => node!, (chosen) => setQuery({ node: chosen })}
  />
{/snippet}

<Page
  title="Query log"
  description="Every name a device asked for, and what minidns answered."
  choice={cluster.data && cluster.data.nodes.length > 1 ? choice : undefined}
>
  {#if log.error}
    <EmptyState
      kind="failed"
      title="The query log could not be loaded."
      action={{ text: 'Retry', onChoose: log.reload }}
    >
      {log.error.message}
    </EmptyState>
  {:else if queries?.length === 0 && !isFiltered}
    <EmptyState action={{ text: 'How to set it up', href: '/settings' }}>
      {#snippet title()}
        No queries yet. Set <code>{cluster.data?.nodes.find((other) => other.name === node)?.address}</code> as the DNS
        server in your router.
      {/snippet}
      Your devices then ask minidns for every name, and each question appears here with its answer.
    </EmptyState>
  {:else}
    <div class="related">
      <div class="controls">
        <div class="filter"><QueryFilter devices={known.data?.devices ?? []} /></div>
        <Checkbox label="Show new queries as they arrive" bind:checked={isLive} />
      </div>
      {#if !isLive && newCount > 0}
        <p class="small secondary">
          <Button look="link" onclick={showNewest}>
            {newCount === 20 ? '20 or more' : newCount} new {newCount === 1 ? 'query' : 'queries'}
          </Button>
          since the list stopped moving
        </p>
      {/if}
      {#if queries?.length === 0}
        <EmptyState
          kind="filtered"
          title={describeNothing({ ...conditions, client: clientName })}
          action={{ text: 'Clear filters', onChoose: () => setQuery(noConditions) }}
        >
          {node} remembers queries since {formatTime(log.data!.rememberedSince)}. Older ones are gone.
        </EmptyState>
      {:else}
        <Table
          label="Queries"
          {columns}
          rows={queries}
          getKey={(query) => query.id}
          detailHref={(query) => withQuery(`/query-log/${query.id}`)}
          waitingFor={node}
          footer={queries &&
            `The ${queries.length} newest. ${node} remembers queries since ${formatTime(log.data!.rememberedSince)}.`}
          loadMore={(hasOlder ?? log.data?.hasOlder) ? { text: 'Older', onChoose: loadOlder } : undefined}
        />
      {/if}
    </div>
  {/if}
</Page>

{#if id}
  {#key id}<QueryDrawer {id} onClose={() => closeTo(withQuery('/query-log'))} />{/key}
{/if}

<style>
  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 16px;
  }

  .filter {
    flex: 1 1 320px;
    min-width: 0;
  }

  .time {
    font-variant-numeric: tabular-nums;
  }
</style>
