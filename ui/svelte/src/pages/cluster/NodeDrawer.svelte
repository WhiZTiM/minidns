<!-- One node: how it is doing, and for root what can be done with it. -->
<script lang="ts">
  import { ApiError } from '../../api/api'
  import { allowJoining, preferNode, revertChange, stopJoining, type ClusterNode } from '../../api/cluster'
  import { formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Section from '../../ui/Section.svelte'
  import Status from '../../ui/Status.svelte'
  import { describeChance } from './describe'
  import NodeHealth from './NodeHealth.svelte'
  import RemoveNode from './RemoveNode.svelte'

  interface Props {
    node: ClusterNode
    isRoot: boolean
    onChanged: () => Promise<void>
    onRemoved: () => void
    onClose: () => void
  }
  let { node, isRoot, onChanged, onRemoved, onClose }: Props = $props()

  const frame = getFrame()

  let asked = $state<'remove' | 'join'>()
  let joinError = $state<string>()
  // How the last action went.
  let result = $state.raw<{ text: string; isRefusal?: boolean }>()

  const cluster = $derived(frame.cluster)
  const isAlone = $derived(cluster.nodes.length === 1)
  const reasonNotToPrefer = $derived.by(() => {
    if (node.name === cluster.primary) return 'It is the primary.'
    if (!cluster.primary) return 'The cluster is choosing a primary.'
    if (node.silentMinutes !== undefined) return 'It cannot be reached.'
    return node.setBack && 'A change stopped DNS here.'
  })
  const reasonNotToJoin = $derived(
    node.name === cluster.servedBy ? undefined : `Open the page of ${node.name} at ${node.address} for this.`,
  )

  async function change(write: () => Promise<void>, text: string) {
    try {
      await write()
      await onChanged()
      result = { text }
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      result = { text: error.message, isRefusal: true }
    }
  }

  function prefer() {
    return change(() => preferNode(node.name), `${node.name} is preferred as primary now.`)
  }

  function revert() {
    const { setting, from } = node.setBack!
    return change(() => revertChange(node.name), `Put back ${setting} to ${from} on all nodes.`)
  }

  async function allow() {
    try {
      await allowJoining(node.name)
      closeDialog()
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
</script>

{#snippet lastRow()}
  <Button kind="danger" onclick={() => (asked = 'remove')}>Remove from the cluster</Button>
  <Button onclick={onClose}>Close</Button>
{/snippet}

<Drawer kicker="Node" title={node.name} isName {onClose} lastRow={isRoot && !isAlone ? lastRow : undefined}>
  <div class="lines">
    <NodeHealth {node} />
    <dl class="facts">
      <div><dt>Address</dt><dd><code>{node.address}</code></dd></div>
      {#if !isAlone}
        <div><dt>Role</dt><dd>{cluster.primary ? node.role : 'Standby'}</dd></div>
        <div><dt>Could it become primary?</dt><dd>{describeChance(node, cluster)}</dd></div>
      {/if}
      <div><dt>Version</dt><dd>{node.version}</dd></div>
    </dl>
    <p class="small"><a href="/health?nodes={encodeURIComponent(node.name)}">Open its charts</a></p>
  </div>
  {#if node.setBack}
    {const { by, at, key, setting, from, to } = $derived(node.setBack)}
    <Section title="A change stopped DNS here">
      <div class="related">
        <p class="secondary">
          At {formatTime(at)} {by} changed {setting} from {from} to {to}. DNS stopped on {node.name} only, so
          {node.name} went back to the settings it had before. The other nodes use the new value.
        </p>
        {#if isRoot}
          <div><Button onclick={revert}>Revert this change on all nodes</Button></div>
          <div><Button href="/settings?nodes={key}">Open the settings of {node.name}</Button></div>
        {/if}
      </div>
    </Section>
  {/if}
  {#if node.joinableUntil}
    <Section title="Waiting to be joined">
      <div class="related">
        <p class="secondary">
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
      </div>
    </Section>
  {/if}
  {#if isRoot && !(isAlone && node.joinableUntil)}
    <Section title="Actions">
      <div class="related">
        {#if !isAlone}
          <div class="row">
            <Button disabled={reasonNotToPrefer} onclick={prefer}>Prefer this node as primary</Button>
            {#if !reasonNotToPrefer}<span class="small secondary">No changes for about 10 seconds.</span>{/if}
          </div>
        {/if}
        {#if !node.joinableUntil}
          <div class="row">
            <Button disabled={reasonNotToJoin} onclick={() => (asked = 'join')}>Allow this node to be joined</Button>
            {#if !reasonNotToJoin}<span class="small secondary">For 10 minutes.</span>{/if}
          </div>
        {/if}
      </div>
    </Section>
  {/if}
  <p role="status" class="small">
    {#if result?.isRefusal}<Status kind="bad"><strong>{result.text}</strong></Status>
    {:else if result}<Status kind="ok">{result.text}</Status>{/if}
  </p>
</Drawer>

{#if asked === 'remove'}
  <RemoveNode {node} {onRemoved} onCancel={closeDialog} />
{:else if asked}
  <Dialog
    title="Allow {node.name} to be joined?"
    action={{ text: 'Allow for 10 minutes', onChoose: allow }}
    onCancel={closeDialog}
    error={joinError}
  >
    For 10 minutes another cluster with the same key can add {node.name}. Its names, lists, settings and users are then
    replaced by those of that cluster.
  </Dialog>
{/if}
