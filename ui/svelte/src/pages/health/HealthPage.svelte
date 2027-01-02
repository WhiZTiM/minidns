<!-- Whether everything works, and what the nodes measured. Each is a tab with its own address. -->
<script lang="ts">
  import { getHealth } from '../../api/health'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import ClusterCharts from './charts/ClusterCharts.svelte'
  import NodeCharts from './charts/NodeCharts.svelte'
  import Overview from './Overview.svelte'
  import SafeMode from './SafeMode.svelte'

  const frame = getFrame()
  const health = load(getHealth)

  const isRoot = $derived(isAtLeast(frame.me, 'root'))
  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const problemCount = $derived(health.data?.checks.filter(({ result }) => result !== 'passing').length)
  const tabs = $derived([
    { text: isAlone ? 'Server' : 'Nodes', path: '/health', href: keepChoices('/health') },
    ...(isAlone ? [] : [{ text: 'Cluster', path: '/health/cluster', href: keepChoices('/health/cluster') }]),
    { text: 'Checks', path: '/health/checks', href: '/health/checks', count: problemCount || undefined },
  ])

  // Shell reads the cluster itself again.
  poll(5, health.reload)

  // What was chosen about the charts stays from one tab to the next.
  function keepChoices(path: string) {
    const kept = ['period', 'nodes'].flatMap((name) => {
      const value = route.query.get(name)
      return value ? [[name, value]] : []
    })
    return kept.length > 0 ? `${path}?${new URLSearchParams(kept)}` : path
  }

  async function reload() {
    await Promise.all([health.reload(), frame.reload()])
  }
</script>

<Page
  title="Health"
  description={route.path === '/health/checks' && health.data?.safeMode && !isRoot
    ? 'Only root can leave safe mode.'
    : 'How busy minidns is, and whether everything works.'}
  {tabs}
  currentHref={tabs.find(({ path }) => path === route.path)?.href}
>
  {#if route.path === '/health'}<NodeCharts />
  {:else if route.path === '/health/cluster'}<ClusterCharts />
  {:else if health.data?.safeMode}
    <SafeMode safeMode={health.data.safeMode} checks={health.data.checks} {isRoot} onChanged={reload} />
  {:else if health.data}<Overview health={health.data} />
  {:else if health.error}
    <EmptyState
      kind="failed"
      title="The health of the nodes could not be loaded."
      action={{ text: 'Retry', onChoose: health.reload }}
    >
      {health.error.message}
    </EmptyState>
  {:else}<LoadingRows waitingFor="the nodes" />{/if}
</Page>
