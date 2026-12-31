<script lang="ts">
  import { ApiError } from '../../api/api'
  import { clearJoin, getJoin, revertChange, type ClusterNode, type Join } from '../../api/cluster'
  import type { Merge } from '../../api/conflicts'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { formatCount, formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import AddNodeDrawer from './AddNodeDrawer.svelte'
  import { describeChance, describeFailover } from './describe'
  import NodeDetails from './NodeDetails.svelte'
  import NodeDrawer from './NodeDrawer.svelte'
  import NodeHealth from './NodeHealth.svelte'
  import Weights from './Weights.svelte'

  interface Props {
    // The name of the node whose drawer is open.
    openName?: string
    isRoot: boolean
    // Undefined while it loads, and null if there was none.
    merge?: Merge | null
    onChanged: () => Promise<void>
  }
  let { openName, isRoot, merge, onChanged }: Props = $props()

  // A node that is being added stands under the others.
  type Row = ClusterNode | Join

  const addHref = '/cluster/add-node'

  const frame = getFrame()
  const join = load(getJoin)

  const cluster = $derived(frame.cluster)
  const isAlone = $derived(cluster.nodes.length === 1)
  const failover = $derived(describeFailover(cluster))
  const openNode = $derived(cluster.nodes.find((node) => node.name === openName))
  const isAdding = $derived(route.path === addHref)
  const isJoined = $derived(join.data?.step === 5)
  const rows = $derived<Row[]>(join.data && !isJoined ? [...cluster.nodes, join.data] : cluster.nodes)

  const name: Column<Row> = { title: 'Node', kind: 'name', text: getName, width: 14, phone: 'title' }
  const version: Column<Row> = { title: 'Version', text: (row) => (isJoin(row) ? '' : row.version), phone: 'more' }
  // Alone it has no role.
  const aloneColumns: Column<Row>[] = [
    name,
    { title: 'Health', cell: health, width: 38, phone: 'second' },
    {
      title: 'Address',
      kind: 'name',
      text: (row) => (isJoin(row) ? '' : row.address),
      width: 32,
      phone: 'title-end',
    },
    version,
  ]
  const clusterColumns: Column<Row>[] = [
    name,
    { title: 'Role', cell: role, width: 13, phone: 'title-end' },
    { title: 'Health', cell: health, width: 34, phone: 'second' },
    {
      title: 'Could it become primary?',
      text: (row) => (isJoin(row) ? '' : describeChance(row, cluster)),
      width: 28,
      phone: 'third',
    },
    version,
  ]

  poll(1, () => {
    if (join.data && !join.data.failure && !isJoined) join.reload()
  })

  // While the drawer is open, it says so itself.
  $effect(() => {
    if (isJoined && !isAdding) finishJoining(join.data!.address)
  })

  function isJoin(row: Row): row is Join {
    return 'step' in row
  }

  function getName(row: Row) {
    return isJoin(row) ? row.address : row.name
  }

  async function finishJoining(address: string) {
    clearJoin()
    await Promise.all([join.reload(), onChanged()])
    showToast({ text: `${address} answers DNS now.` })
  }

  async function revert({ name, setBack }: ClusterNode) {
    try {
      await revertChange(name)
      await onChanged()
      showToast({ text: `Put back ${setBack!.setting} to ${setBack!.from} on all nodes.` })
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }

  function closeDrawer() {
    closeTo('/cluster')
  }

  async function finishRemoving() {
    closeDrawer()
    await onChanged()
    showToast({ text: 'Removed the node from the cluster.' })
  }

  async function finishWeights() {
    await onChanged()
    closeDrawer()
  }
</script>

{#snippet role(row: Row)}
  {#if !isJoin(row)}<span class="secondary">{cluster.primary ? row.role : 'Standby'}</span>{/if}
{/snippet}
{#snippet health(row: Row)}
  {#if !isJoin(row)}<NodeHealth node={row} />
  {:else if row.failure}<Status kind="bad"><strong>Was not added</strong></Status>
  {:else}
    <Status detail={row.copied > 0 ? `${formatCount(row.copied)} of ${formatCount(row.total)} items copied.` : undefined}>
      Being added
    </Status>
  {/if}
{/snippet}
{#snippet below(row: Row)}
  {#if !isJoin(row)}
    <div class="lines">
      {#if row.setBack}
        <p class="small secondary">A change of {row.setBack.setting} stopped DNS here.</p>
        {#if isRoot}
          <div class="row"><Button onclick={() => revert(row)}>Revert this change on all nodes</Button></div>
        {/if}
      {/if}
      {#if row.joinableUntil}
        <p class="small secondary">Waiting to be joined by another cluster until {formatTime(row.joinableUntil)}.</p>
      {/if}
    </div>
  {/if}
{/snippet}

<div class="stack">
  <Verdict kind={failover.kind} title={failover.title}>{failover.sentence}</Verdict>
  <Table
    label="Nodes"
    columns={isAlone ? aloneColumns : clusterColumns}
    {rows}
    getKey={getName}
    detailHref={(row) => (isJoin(row) ? addHref : `/cluster/nodes/${encodeURIComponent(row.name)}`)}
    hasBelow={(row) => !isJoin(row) && Boolean(row.setBack || row.joinableUntil)}
    {below}
  />
  {#if !isAlone}<NodeDetails {cluster} {isRoot} {merge} />{/if}
</div>

{#if openNode}
  {#key openNode.name}
    <NodeDrawer node={openNode} {isRoot} {onChanged} onRemoved={finishRemoving} onClose={closeDrawer} />
  {/key}
{:else if openName}
  <Drawer title="This node is gone" onClose={closeDrawer}>
    <EmptyState title="It was removed from the cluster, or the address is wrong." />
  </Drawer>
{:else if isAdding}
  <AddNodeDrawer join={join.data} error={join.error} {isRoot} onReload={join.reload} onClose={closeDrawer} />
{:else if route.path === '/cluster/weights' && isRoot && !isAlone}
  <Weights {cluster} onSaved={finishWeights} onClose={closeDrawer} />
{/if}
