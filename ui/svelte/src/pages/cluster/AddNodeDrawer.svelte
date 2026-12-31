<!-- Adding a node: first its address, then the steps. They go on when the drawer is closed. -->
<script lang="ts">
  import type { ApiError } from '../../api/api'
  import { addNode, clearJoin, getByWeight, type Join } from '../../api/cluster'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Section from '../../ui/Section.svelte'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import JoinProgress from './JoinProgress.svelte'

  interface Props {
    // Undefined while it loads, and null if no node is being added.
    join: Join | null | undefined
    error?: ApiError
    isRoot: boolean
    onReload: () => Promise<void>
    onClose: () => void
  }
  let { join, error, isRoot, onReload, onClose }: Props = $props()

  const frame = getFrame()

  // After every node, or before one of them. Never before the first: the primary stays the same. A place without a
  // free weight is left out, and without any the weights have to be changed first.
  const places = $derived.by(() => {
    const nodes = getByWeight(frame.cluster.nodes)
    const last = nodes.at(-1)!
    const others = nodes.slice(1).map((node, place) => ({
      weight: Math.floor((node.weight + nodes[place].weight) / 2),
      above: node.weight,
      text: `Before ${node.name}`,
    }))
    const end = { weight: Math.floor(last.weight / 2), above: 0, text: `Last, after ${last.name}` }
    const free = [end, ...others.reverse()].filter(({ weight, above }) => weight > above)
    return free.map(({ weight, text }) => ({ value: String(weight), text: `${text} (weight ${weight})` }))
  })

  // svelte-ignore state_referenced_locally
  let form = $state.raw(new FormState({ address: '', weight: places[0]?.value ?? '' }))
  // After "Change the address" the attempt that failed is of no interest any more.
  let isEditing = $state(false)

  const shownJoin = $derived(error || isEditing ? undefined : join)

  async function add() {
    if (!(await form.send(({ address, weight }) => addNode(address.trim(), Number(weight))))) return
    await onReload()
    isEditing = false
  }

  async function retry() {
    fillForm()
    await add()
  }

  function changeAddress() {
    fillForm()
    isEditing = true
  }

  function fillForm() {
    const { address, weight } = join!
    form = new FormState({ address, weight: String(weight) })
  }

  async function giveUp() {
    clearJoin()
    onClose()
    await onReload()
  }

  function describePlace(weight: number) {
    return places.find(({ value }) => value === String(weight))?.text ?? `By its weight, ${weight}`
  }
</script>

{#snippet lastRow()}
  {#if shownJoin?.failure && isRoot}
    <Button onclick={giveUp}>Do not add it</Button>
    <div class="right wide-buttons">
      <Button onclick={changeAddress}>Change the address</Button>
      <Button look="primary" onclick={retry}>Try again</Button>
    </div>
  {:else}
    <div class="right wide-buttons"><Button onclick={onClose}>Close</Button></div>
  {/if}
{/snippet}

<Drawer title="Add a node" hasChanges={form.hasChanges} {onClose} lastRow={shownJoin ? lastRow : undefined}>
  {#if error}
    <EmptyState
      kind="failed"
      title="The state of the new node could not be loaded."
      action={{ text: 'Retry', onChoose: onReload }}
    >
      {error.message}
    </EmptyState>
  {:else if join === undefined}
    <LoadingRows waitingFor="the primary" />
  {:else if shownJoin}
    <JoinProgress join={shownJoin} takesOver={describePlace(shownJoin.weight)} />
  {:else if !isRoot}
    <EmptyState title="Only root can add a node." />
  {:else if places.length === 0}
    <EmptyState
      title="No weight is free for another node."
      action={{ text: 'Change weights', href: '/cluster/weights' }}
    >
      The weights of the nodes are next to each other. Leave room between them, or below the lowest.
    </EmptyState>
  {:else}
    <p class="secondary">Another machine that answers DNS, so that names keep working when one stops.</p>
    <Section title="On the new machine, first">
      <ol>
        <li>Install minidns.</li>
        <li>
          Put this cluster’s key in its <code>config.yaml</code> and restart it.
          <p class="small secondary">
            The key is in <code>config.yaml</code> on this node. minidns never shows it.
          </p>
        </li>
        <li>
          A machine that was never set up now waits to be joined.
          <p class="small secondary">
            On one that is in use, open Cluster, open its node and choose “Allow this node to be joined”.
          </p>
        </li>
      </ol>
    </Section>
    <Form submitText="Add node" save={form.save} onSubmit={add} onCancel={onClose}>
      <TextField
        label="Address of the new node"
        isName
        autocomplete="off"
        bind:value={form.values.address}
        hint="minidns reaches it on port 6813."
        error={form.errors.address}
      />
      {#if places.length > 1}
        <Select
          label="When the primary fails, this node takes over"
          bind:value={form.values.weight}
          options={places}
          hint="Adding a node never changes which node is the primary now."
        />
      {/if}
      <div class="small">
        <Status kind="warn">
          Everything set on the new node is replaced by this cluster’s: its names, lists and settings, and its users
          too. Whoever signs in there afterwards needs an account of this cluster.
        </Status>
      </div>
    </Form>
  {/if}
</Drawer>

<style>
  .right {
    margin-left: auto;
  }

  @media (width < 768px) {
    .right {
      flex: 1 1 100%;
    }
  }

  ol {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding-left: 20px;
    list-style: decimal;
  }
</style>
