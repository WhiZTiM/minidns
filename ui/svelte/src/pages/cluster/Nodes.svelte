<script lang="ts">
  import { ApiError } from '../../api/api'
  import { allowJoining, preferNode, revertChange, stopJoining, type ClusterNode } from '../../api/cluster'
  import type { Merge } from '../../api/conflicts'
  import { formatMinutes, formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Menu from '../../ui/Menu.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import { describeChance, describeFailover } from './describe'
  import NodeDetails from './NodeDetails.svelte'
  import RemoveNode from './RemoveNode.svelte'
  import Weights from './Weights.svelte'

  interface Props {
    isRoot: boolean
    // Undefined while it loads, and null if there was none.
    merge?: Merge | null
    onChanged: () => Promise<void>
  }
  let { isRoot, merge, onChanged }: Props = $props()

  const frame = getFrame()

  let asked = $state.raw<{ node: ClusterNode; about: 'remove' | 'join' }>()
  let joinError = $state<string>()

  const cluster = $derived(frame.cluster)
  const isAlone = $derived(cluster.nodes.length === 1)
  const failover = $derived(describeFailover(cluster))

  const name: Column<ClusterNode> = { title: 'Node', kind: 'name', text: ({ name }) => name, width: 13, phone: 'title' }
  const version: Column<ClusterNode> = { title: 'Version', text: ({ version }) => version, phone: 'more' }
  const actionColumns: Column<ClusterNode>[] = $derived(
    isRoot ? [{ title: 'Actions', kind: 'action', cell: actions, width: 6 }] : [],
  )
  // Alone it has no role.
  const aloneColumns: Column<ClusterNode>[] = $derived([
    name,
    { title: 'Health', cell: health, width: 32, phone: 'second' },
    { title: 'Address', kind: 'name', text: ({ address }) => address, width: 28, phone: 'title-end' },
    version,
    ...actionColumns,
  ])
  const clusterColumns: Column<ClusterNode>[] = $derived([
    name,
    { title: 'Role', cell: role, width: 13, phone: 'title-end' },
    { title: 'Health', cell: health, width: 32, phone: 'second' },
    {
      title: 'Could it become primary?',
      text: (node) => describeChance(node, cluster),
      width: 28,
      phone: 'third',
    },
    version,
    ...actionColumns,
  ])

  function getActions(node: ClusterNode) {
    const isHere = node.name === cluster.servedBy
    const join = {
      text: 'Allow this node to be joined',
      detail: 'for 10 minutes',
      disabled: isHere ? undefined : `Open the page of ${node.name} at ${node.address} for this`,
      onChoose: () => (asked = { node, about: 'join' }),
    }
    if (isAlone) return [join]
    return [
      {
        text: 'Prefer this node as primary',
        detail: 'no changes for about 10 seconds',
        disabled: getReasonNotToPrefer(node),
        onChoose: () => prefer(node),
      },
      join,
      { text: 'Remove from the cluster', onChoose: () => (asked = { node, about: 'remove' }) },
    ]
  }

  function getReasonNotToPrefer({ name, silentMinutes, setBack }: ClusterNode) {
    if (name === cluster.primary) return 'It is the primary'
    if (!cluster.primary) return 'The cluster is choosing a primary'
    if (silentMinutes !== undefined) return 'It cannot be reached'
    return setBack && 'A change stopped DNS there'
  }

  async function prefer({ name }: ClusterNode) {
    await change(() => preferNode(name), `${name} becomes the primary in about 10 seconds.`)
  }

  async function revert({ name, setBack }: ClusterNode) {
    await change(() => revertChange(name), `Put back ${setBack!.setting} to ${setBack!.from} on all nodes.`)
  }

  async function change(write: () => Promise<void>, text: string) {
    try {
      await write()
      await onChanged()
      showToast({ text })
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }

  async function allow() {
    try {
      await allowJoining(asked!.node.name)
      asked = undefined
      await onChanged()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      joinError = error.message
    }
  }

  function closeDialog() {
    asked = undefined
    joinError = undefined
  }

  async function finishRemoving(name: string) {
    await onChanged()
    showToast({ text: `Removed ${name} from the cluster.` })
  }

  function closeWeights() {
    closeTo('/cluster')
  }

  async function finishWeights() {
    await onChanged()
    closeWeights()
  }
</script>

{#snippet role(node: ClusterNode)}
  <span class="secondary">{cluster.primary ? node.role : 'Standby'}</span>
{/snippet}
{#snippet health({ silentMinutes, setBack }: ClusterNode)}
  {#if silentMinutes !== undefined}
    <Status kind="bad"><strong>No answer for {formatMinutes(silentMinutes)}</strong></Status>
  {:else if setBack}<Status kind="warn"><strong>Answering, with its last working settings</strong></Status>
  {:else}<Status kind="ok">Answering</Status>{/if}
{/snippet}
{#snippet actions(node: ClusterNode)}
  <Menu look="borderless" icon="more" aria-label="Actions for {node.name}" items={getActions(node)} />
{/snippet}
{#snippet below(node: ClusterNode)}
  <div class="related">
    {#if node.setBack}
      {const { by, at, key, setting, from, to } = $derived(node.setBack)}
      <p class="note small secondary">
        At {formatTime(at)} {by} changed {setting} from {from} to {to}. DNS stopped on {node.name} only, so {node.name}
        went back to the settings it had before. The other nodes use the new value.
      </p>
      {#if isRoot}
        <div class="row">
          <Button onclick={() => revert(node)}>Revert this change on all nodes</Button>
          <Button href="/settings?nodes={key}">Open the settings of {node.name}</Button>
        </div>
      {/if}
    {/if}
    {#if node.joinableUntil}
      <p class="note small secondary">
        Another cluster with the same key can add {node.name} until {formatTime(node.joinableUntil)}. Everything set
        here is replaced then.
      </p>
      {#if isRoot}
        <div class="row">
          <Button onclick={() => change(() => stopJoining(node.name), `${node.name} can no longer be joined.`)}>
            Stop waiting
          </Button>
        </div>
      {/if}
    {/if}
  </div>
{/snippet}

<div class="stack">
  <Verdict kind={failover.kind} title={failover.title}>{failover.sentence}</Verdict>
  <Table
    label="Nodes"
    columns={isAlone ? aloneColumns : clusterColumns}
    rows={cluster.nodes}
    getKey={({ name }) => name}
    hasBelow={({ setBack, joinableUntil }) => Boolean(setBack || joinableUntil)}
    {below}
  />
  {#if !isAlone}<NodeDetails {cluster} {isRoot} {merge} />{/if}
</div>

{#if asked?.about === 'remove'}
  {const node = $derived(asked.node)}
  <RemoveNode {node} onRemoved={() => finishRemoving(node.name)} onCancel={closeDialog} />
{:else if asked}
  <Dialog
    title="Allow {asked.node.name} to be joined?"
    action={{ text: 'Allow for 10 minutes', onChoose: allow }}
    onCancel={closeDialog}
    error={joinError}
  >
    For 10 minutes another cluster with the same key can add {asked.node.name}. Its names, lists, settings and users are
    then replaced by those of that cluster.
  </Dialog>
{/if}
{#if route.path === '/cluster/weights' && isRoot && !isAlone}
  <Weights {cluster} onSaved={finishWeights} onClose={closeWeights} />
{/if}

<style>
  .note {
    max-width: 640px;
    text-wrap: pretty;
  }
</style>
