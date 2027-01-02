<!-- The nodes, and what waits for a decision. How they are doing is on the page Health. -->
<script lang="ts">
  import { getMerge, type Merge } from '../../api/conflicts'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import Conflicts from './Conflicts.svelte'
  import MergeReport from './MergeReport.svelte'
  import Nodes from './Nodes.svelte'
  import TurnOn from './TurnOn.svelte'

  // The name of the node whose drawer is open.
  let { node }: { node?: string } = $props()

  const frame = getFrame()
  const merge = load(getMerge)

  const isRoot = $derived(isAtLeast(frame.me, 'root'))
  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const conflictCount = $derived(merge.data?.items.length)
  const isConflicts = $derived(route.path === '/cluster/conflicts')
  // One tab alone says nothing.
  const tabs = $derived(conflictCount || isConflicts ? [
    { text: 'Nodes', href: '/cluster', count: isAlone ? undefined : frame.cluster.nodes.length },
    {
      text: conflictCount ? 'Conflicts' : 'Merge report',
      href: '/cluster/conflicts',
      count: conflictCount || undefined,
    },
  ] : [])
  const description = $derived.by(() => {
    if (isRoot) return 'The machines that answer DNS together.'
    if (isConflicts && conflictCount) return 'Only root can choose which side is kept.'
    return 'Only root can change the cluster.'
  })

  // Shell reads the cluster itself again.
  poll(5, merge.reload)

  function describeQuestion({ items, sides }: Merge) {
    return [...items.map(({ id }) => id), ...sides.map(({ node }) => node)].join()
  }

  async function reload() {
    await Promise.all([merge.reload(), frame.reload()])
  }
</script>

<Page
  title="Cluster"
  {description}
  {tabs}
  currentHref={isConflicts ? route.path : '/cluster'}
  action={isRoot && !isConflicts && !frame.cluster.isOff ? { text: 'Add node', href: '/cluster/add-node' } : undefined}
>
  {#if !isConflicts}
    {#if frame.cluster.isOff}<TurnOn />{:else}<Nodes openName={node} {isRoot} merge={merge.data} onChanged={reload} />{/if}
  {:else if merge.data === undefined && merge.error}
    <EmptyState
      kind="failed"
      title="The conflicts could not be loaded."
      action={{ text: 'Retry', onChoose: merge.reload }}
    >
      {merge.error.message}
    </EmptyState>
  {:else if merge.data === undefined}
    <LoadingRows waitingFor="the nodes" />
  {:else if merge.data?.items.length}
    <!-- A choice is about these items and sides, so it starts again when they change. -->
    {#key describeQuestion(merge.data)}<Conflicts merge={merge.data} {isRoot} onChanged={reload} />{/key}
  {:else if merge.data}
    <MergeReport merge={merge.data} />
  {:else}
    <EmptyState title="The nodes have not lost each other yet." />
  {/if}
</Page>
