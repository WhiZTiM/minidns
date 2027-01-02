<!-- The nodes, their health, and what waits for a decision. Each is a tab with its own address. -->
<script lang="ts">
  import { getMerge, type Merge } from '../../api/conflicts'
  import { getHealth } from '../../api/health'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import Charts from './charts/Charts.svelte'
  import Conflicts from './Conflicts.svelte'
  import Health from './Health.svelte'
  import MergeReport from './MergeReport.svelte'
  import Nodes from './Nodes.svelte'
  import SafeMode from './SafeMode.svelte'
  import TurnOn from './TurnOn.svelte'

  // The name of the node whose drawer is open.
  let { node }: { node?: string } = $props()

  const frame = getFrame()
  const health = load(getHealth)
  const merge = load(getMerge)

  const isRoot = $derived(isAtLeast(frame.me, 'root'))
  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const problemCount = $derived(health.data?.checks.filter((check) => check.result !== 'passing').length)
  const conflictCount = $derived(merge.data?.items.length)
  const isConflicts = $derived(route.path === '/cluster/conflicts')
  const tabs = $derived([
    { text: 'Nodes', href: '/cluster', count: isAlone ? undefined : frame.cluster.nodes.length },
    { text: 'Health', href: '/cluster/health', count: problemCount || undefined },
    { text: 'Charts', href: '/cluster/charts' },
    ...(conflictCount || isConflicts
      ? [
          {
            text: conflictCount ? 'Conflicts' : 'Merge report',
            href: '/cluster/conflicts',
            count: conflictCount || undefined,
          },
        ]
      : []),
  ])
  const description = $derived.by(() => {
    if (isRoot) return 'The machines that answer DNS together.'
    if (isConflicts && conflictCount) return 'Only root can choose which side is kept.'
    return health.data?.safeMode ? 'Only root can leave safe mode.' : 'Only root can change the cluster.'
  })
  const isCharts = $derived(route.path === '/cluster/charts')
  const isNodes = $derived(!isConflicts && !isCharts && route.path !== '/cluster/health')
  const shown = $derived(isConflicts ? merge : health)

  // Shell reads the cluster itself again.
  poll(5, () => {
    health.reload()
    merge.reload()
  })

  function describeQuestion({ items, sides }: Merge) {
    return [...items.map(({ id }) => id), ...sides.map(({ node }) => node)].join()
  }

  async function reload() {
    await Promise.all([health.reload(), merge.reload(), frame.reload()])
  }
</script>

<Page
  title="Cluster"
  {description}
  {tabs}
  currentHref={isNodes ? '/cluster' : route.path}
  action={isRoot && isNodes && !frame.cluster.isOff ? { text: 'Add node', href: '/cluster/add-node' } : undefined}
>
  {#if isNodes}
    {#if frame.cluster.isOff}<TurnOn />{:else}<Nodes openName={node} {isRoot} merge={merge.data} onChanged={reload} />{/if}
  {:else if isCharts}
    <Charts />
  {:else if shown.data === undefined && shown.error}
    <EmptyState
      kind="failed"
      title={isConflicts ? 'The conflicts could not be loaded.' : 'The health of the nodes could not be loaded.'}
      action={{ text: 'Retry', onChoose: shown.reload }}
    >
      {shown.error.message}
    </EmptyState>
  {:else if shown.data === undefined}
    <LoadingRows waitingFor="the nodes" />
  {:else if isConflicts}
    {#if merge.data?.items.length}
      <!-- A choice is about these items and sides, so it starts again when they change. -->
      {#key describeQuestion(merge.data)}<Conflicts merge={merge.data} {isRoot} onChanged={reload} />{/key}
    {:else if merge.data}
      <MergeReport merge={merge.data} />
    {:else}
      <EmptyState title="The nodes have not lost each other yet." />
    {/if}
  {:else if health.data?.safeMode}
    <SafeMode safeMode={health.data.safeMode} checks={health.data.checks} {isRoot} onChanged={reload} />
  {:else if health.data}
    <Health health={health.data} />
  {/if}
</Page>
