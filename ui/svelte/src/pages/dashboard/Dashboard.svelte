<script lang="ts">
  import { tick } from 'svelte'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { getBlockedForDevice, getFirstQueries } from '../../api/querylog'
  import { isAtLeast } from '../../api/session'
  import { getStats } from '../../api/stats'
  import { formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { blocking, pauseBlocking } from '../../pause.svelte'
  import { closeTo, getChoice, go, route, setQuery, withQuery } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { focusPageTitle } from '../../ui/focus'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import WhyName from '../WhyName.svelte'
  import Activity from './Activity.svelte'
  import BusiestClients from './BusiestClients.svelte'
  import { nodeNames, ranges } from './choices'
  import FirstQueries from './FirstQueries.svelte'
  import LiveCheck from './LiveCheck.svelte'
  import MostBlockedNames from './MostBlockedNames.svelte'
  import PauseButton from './PauseButton.svelte'
  import PauseDrawer from './PauseDrawer.svelte'
  import SetupAddress from './SetupAddress.svelte'

  const node = $derived(getChoice('node', nodeNames) ?? 'all')
  const range = $derived(getChoice('range', ranges) ?? '24h')
  const explainedName = $derived(route.query.get('why'))

  const frame = getFrame()
  const canPause = $derived(isAtLeast(frame.me, 'editor'))
  // The drawer that pauses has an address. There is nothing to pause while blocking is paused.
  const isPausing = $derived(route.query.has('pause') && canPause && !blocking.pause && !explainedName)
  const blocks = load(getBlockedForDevice)
  const stats = load(() => getStats({ node, range }))
  // Read again when the first one arrives.
  const first = load(async () => (isFresh ? undefined : getFirstQueries()))
  // The end of setup, until a person opens the dashboard.
  let isWelcoming = $state(false)

  const isFresh = $derived(stats.data?.queries === 0)
  const asked = $derived.by(() => {
    const time = blocks.data?.find((block) => block.name === explainedName)?.time
    return time ? `at ${formatTime(time)} on ${frame.cluster.servedBy}` : undefined
  })

  const address = $derived(frame.cluster.nodes.find((node) => node.name === frame.cluster.servedBy)!.address)

  $effect(() => {
    if (isFresh) isWelcoming = true
  })

  // A server with no queries yet has another title. If the old one had the focus, the new one gets it.
  $effect.pre(() => {
    void isFresh
    if (document.activeElement?.matches('h1')) tick().then(focusPageTitle)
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

  function pause(minutes: number | null) {
    pauseBlocking(minutes)
    closePause()
  }

  function closePause() {
    closeTo(withQuery('/', { pause: undefined }))
  }
</script>

<svelte:head><title>Dashboard - minidns</title></svelte:head>

{#snippet setupAddress()}
  <SetupAddress {address} />
{/snippet}
{#snippet pauseButton()}
  {#if canPause}<PauseButton onOpen={() => go(withQuery('/', { pause: '1' }))} />{/if}
{/snippet}

{#snippet numbers()}
  {#if stats.data}
    <Activity
      stats={stats.data}
      bind:node={() => node, (chosen) => setQuery({ node: chosen === 'all' ? undefined : chosen })}
      bind:range={() => range, (chosen) => setQuery({ range: chosen === '24h' ? undefined : chosen })}
      aside={pauseButton}
    />
    <div class="rankings">
      <MostBlockedNames names={stats.data.topBlocked} onExplain={explain} />
      <BusiestClients clients={stats.data.topClients} />
    </div>
  {:else}
    <!-- Blocking can be paused without the numbers. -->
    <div class="alone">{@render pauseButton()}</div>
    {#if stats.error}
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
  {/if}
{/snippet}

<main>
  {#if isWelcoming && !isFresh && first.data}
    <FirstQueries first={first.data} {address} onOpen={openDashboard} />
  {:else if isFresh}
    <div class="columns">
      <Verdict kind="ok" title="DNS is ready. No queries have arrived yet." isPageTitle actions={setupAddress}>
        Set this address as the DNS server in your router. This page shows the first query as soon as it arrives.
      </Verdict>
      <LiveCheck {address} />
    </div>
  {:else}
    <h1 class="visually-hidden" tabindex="-1">Dashboard</h1>
    {@render numbers()}
  {/if}
</main>

{#if isPausing}
  <PauseDrawer
    device={frame.me.device}
    blocks={blocks.data}
    onPause={pause}
    onExplain={explain}
    onClose={closePause}
  />
{/if}
{#if explainedName}
  <WhyName
    name={explainedName}
    client={frame.me.device.address}
    {asked}
    onClose={() => closeTo(withQuery('/', { why: undefined }))}
  />
{/if}

<style>
  .alone {
    display: flex;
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

  @media (width < 768px) {
    .rankings {
      gap: 32px;
    }
  }
</style>
