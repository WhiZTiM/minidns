<script lang="ts">
  import { tick } from 'svelte'
  import { getBlocklists } from '../../api/blocklists'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { getBlockedForDevice, getFirstQueries } from '../../api/querylog'
  import { isAtLeast } from '../../api/session'
  import { getStats } from '../../api/stats'
  import { formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { blocking } from '../../pause.svelte'
  import { closeTo, getChoice, go, route, setQuery, withQuery } from '../../routing.svelte'
  import { getSummary } from '../../summary'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { focusPageTitle } from '../../ui/focus'
  import { isPhone } from '../../ui/isPhone'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import WhyName from '../WhyName.svelte'
  import Activity from './Activity.svelte'
  import BusiestClients from './BusiestClients.svelte'
  import { nodeNames, ranges } from './choices'
  import FirstQueries from './FirstQueries.svelte'
  import LiveCheck from './LiveCheck.svelte'
  import MostBlockedNames from './MostBlockedNames.svelte'
  import NeedsAttention from './NeedsAttention.svelte'
  import NodeList from './NodeList.svelte'
  import SetupAddress from './SetupAddress.svelte'
  import SitePanel from './SitePanel.svelte'

  const node = $derived(getChoice('node', nodeNames) ?? 'all')
  const range = $derived(getChoice('range', ranges) ?? '24h')
  const explainedName = $derived(route.query.get('why'))

  const frame = getFrame()
  const blocks = load(getBlockedForDevice)
  const blocklists = load(getBlocklists)
  const stats = load(() => getStats({ node, range }))
  // Read again when the first one arrives.
  const first = load(async () => (isFresh ? undefined : getFirstQueries()))
  // The end of setup, until a person opens the dashboard.
  let isWelcoming = $state(false)

  const isFresh = $derived(stats.data?.queries === 0)
  const oldLists = $derived(blocklists.data?.lists.filter((list) => list.isOn && list.problem) ?? [])
  const summary = $derived.by(() => {
    if (!isFresh) return getSummary(frame.cluster, blocking.pause, blocking.now)
    return {
      mark: 'ok' as const,
      verdict: 'DNS is ready. No queries have arrived yet.',
      sentence:
        'Set this address as the DNS server in your router. This page shows the first query as soon as it arrives.',
    }
  })
  const asked = $derived.by(() => {
    const time = blocks.data?.find((block) => block.name === explainedName)?.time
    return time ? `at ${formatTime(time)} on ${frame.cluster.servedBy}` : undefined
  })

  const address = $derived(frame.cluster.nodes.find((node) => node.name === frame.cluster.servedBy)!.address)

  $effect(() => {
    if (isFresh) isWelcoming = true
  })

  // The title that had the focus is gone when the first query arrives.
  $effect(() => {
    if (isWelcoming && !isFresh && first.data && document.activeElement === document.body) focusPageTitle()
  })

  poll(2, () => {
    if (isFresh) stats.reload()
  })
  poll(10, stats.reload)

  async function openDashboard() {
    isWelcoming = false
    await tick()
    focusPageTitle()
  }

  function explain(name: string) {
    go(withQuery('/', { why: name }))
  }
</script>

<svelte:head><title>Dashboard - minidns</title></svelte:head>

{#snippet setupAddress()}
  <SetupAddress {address} />
{/snippet}
{#snippet site()}
  {#if blocks.data}
    <SitePanel
      device={frame.me.device}
      canPause={isAtLeast(frame.me, 'editor')}
      blocks={blocks.data}
      onExplain={explain}
    />
  {/if}
{/snippet}

{#snippet numbers()}
  {#if stats.data}
    <Activity
      stats={stats.data}
      bind:node={() => node, (chosen) => setQuery({ node: chosen === 'all' ? undefined : chosen })}
      bind:range={() => range, (chosen) => setQuery({ range: chosen === '24h' ? undefined : chosen })}
    />
    <div class="rankings">
      <MostBlockedNames names={stats.data.topBlocked} onExplain={explain} />
      <BusiestClients clients={stats.data.topClients} />
    </div>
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
{/snippet}

<main>
  {#if isWelcoming && !isFresh && first.data}
    <FirstQueries first={first.data} {address} onOpen={openDashboard} />
  {:else}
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
          <NodeList nodes={frame.cluster.nodes} queries={stats.data?.queriesByNode} {range} />
          {#if oldLists.length > 0}<NeedsAttention lists={oldLists} />{/if}
        {/if}
      </div>
      {#if isFresh}<LiveCheck {address} />{:else if !isPhone.current}{@render site()}{/if}
    </div>
    {#if !isFresh}{@render numbers()}{/if}
  {/if}
</main>

{#if explainedName}
  <WhyName
    name={explainedName}
    client={frame.me.device.address}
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
