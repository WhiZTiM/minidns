<script lang="ts">
  import { getBlocklists } from '../../api/blocklists'
  import { getCluster } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import { getBlockedForDevice } from '../../api/querylog'
  import { getMe } from '../../api/session'
  import { getStats } from '../../api/stats'
  import { formatTime } from '../../format'
  import { blocking } from '../../pause.svelte'
  import { closeTo, getChoice, go, route, setQuery, withQuery } from '../../routing.svelte'
  import { getSummary } from '../../summary'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { isPhone } from '../../ui/isPhone'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import WhyName from '../WhyName.svelte'
  import Activity from './Activity.svelte'
  import BusiestClients from './BusiestClients.svelte'
  import { nodeNames, ranges } from './choices'
  import MostBlockedNames from './MostBlockedNames.svelte'
  import NeedsAttention from './NeedsAttention.svelte'
  import NodeList from './NodeList.svelte'
  import SetupAddress from './SetupAddress.svelte'
  import SitePanel from './SitePanel.svelte'

  const node = $derived(getChoice('node', nodeNames) ?? 'all')
  const range = $derived(getChoice('range', ranges) ?? '24h')
  const explainedName = $derived(route.query.get('why'))

  const cluster = load(getCluster)
  const me = load(getMe)
  const blocks = load(getBlockedForDevice)
  const blocklists = load(getBlocklists)
  const stats = load(() => getStats({ node, range }))

  const isFresh = $derived(stats.data?.queries === 0)
  const oldLists = $derived(blocklists.data?.lists.filter((list) => list.isOn && list.problem) ?? [])
  const summary = $derived.by(() => {
    if (!cluster.data) return undefined
    if (!isFresh) return getSummary(cluster.data, blocking.pause, blocking.now)
    return {
      mark: 'ok' as const,
      verdict: 'DNS is ready. No queries have arrived yet.',
      sentence:
        'Set this address as the DNS server in your router. This page shows the first query as soon as it arrives.',
    }
  })
  const asked = $derived.by(() => {
    const time = blocks.data?.find((block) => block.name === explainedName)?.time
    return time ? `at ${formatTime(time)} on ${cluster.data?.servedBy}` : undefined
  })

  function explain(name: string) {
    go(withQuery('/', { why: name }))
  }
</script>

<svelte:head><title>Dashboard - minidns</title></svelte:head>

{#snippet setupAddress()}
  <SetupAddress address={cluster.data!.nodes.find((node) => node.name === cluster.data!.servedBy)!.address} />
{/snippet}
{#snippet site()}
  {#if me.data && blocks.data}
    <SitePanel device={me.data.device} blocks={blocks.data} onExplain={explain} />
  {/if}
{/snippet}

<main>
  {#if cluster.data && summary}
    <div class="columns">
      <div class="status">
        <Verdict
          kind={summary.mark}
          title={summary.verdict}
          isPageTitle
          actions={isFresh ? setupAddress : undefined}
        >
          {summary.sentence}
        </Verdict>
        {#if !isFresh}
          <!-- A phone shows the panel before the nodes. The order in the document follows what is seen. -->
          {#if isPhone.current}{@render site()}{/if}
          <NodeList nodes={cluster.data.nodes} queries={stats.data?.queriesByNode} {range} />
          {#if oldLists.length > 0}<NeedsAttention lists={oldLists} />{/if}
        {/if}
      </div>
      {#if !isFresh && !isPhone.current}{@render site()}{/if}
    </div>
  {/if}

  {#if stats.data}
    <Activity
      stats={stats.data}
      bind:node={() => node, (chosen) => setQuery({ node: chosen === 'all' ? undefined : chosen })}
      bind:range={() => range, (chosen) => setQuery({ range: chosen === '24h' ? undefined : chosen })}
    />
    {#if !isFresh}
      <div class="rankings">
        <MostBlockedNames names={stats.data.topBlocked} onExplain={explain} />
        <BusiestClients clients={stats.data.topClients} />
      </div>
    {/if}
  {:else if stats.error}
    <EmptyState
      kind="failed"
      title="The numbers could not be loaded."
      action={{ text: 'Retry', onChoose: stats.reload }}
    >
      {stats.error.message}
    </EmptyState>
  {:else}
    <LoadingRows waitingFor="the nodes" />
  {/if}
</main>

{#if explainedName && me.data}
  <WhyName
    name={explainedName}
    client={me.data.device.address}
    {asked}
    onClose={() => closeTo(withQuery('/', { why: undefined }))}
  />
{/if}

<style>
  .status {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .rankings {
    display: grid;
    gap: 40px 48px;
  }

  @media (width >= 1120px) {
    .rankings {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  /* The sections of the status column are 32 apart when the panel is below them. */
  @media (768px <= width < 1120px) {
    .status {
      gap: 32px;
    }
  }

  @media (width < 768px) {
    .rankings {
      gap: 32px;
    }
  }
</style>
