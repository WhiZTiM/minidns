<script lang="ts">
  import { addNode, clearJoin, getByWeight, getJoin } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { askBeforeLeaving, closeTo } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import Section from '../../ui/Section.svelte'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import JoinProgress from './JoinProgress.svelte'

  const frame = getFrame()
  const join = load(getJoin)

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

  askBeforeLeaving(() => form.hasChanges && 'The new node')

  poll(1, () => {
    if (join.data && !join.data.failure && join.data.step < 5) join.reload()
  })

  async function add() {
    if (await form.send(({ address, weight }) => addNode(address.trim(), Number(weight)))) await showProgress()
  }

  async function retry() {
    const { address, weight } = join.data!
    form = new FormState({ address, weight: String(weight) })
    await add()
  }

  async function showProgress() {
    await join.reload()
    isEditing = false
  }

  function changeAddress() {
    const { address, weight } = join.data!
    form = new FormState({ address, weight: String(weight) })
    isEditing = true
  }

  async function finish() {
    clearJoin()
    await frame.reload()
    closeTo('/cluster')
  }

  function describePlace(weight: number) {
    return places.find(({ value }) => value === String(weight))?.text ?? `By its weight, ${weight}`
  }
</script>

<Page
  title="Add a node"
  description="Another machine that answers DNS, so that names keep working when one stops."
  parents={[{ text: 'Cluster', href: '/cluster' }]}
>
  {#if !isAtLeast(frame.me, 'root')}
    <EmptyState title="Only root can add a node." action={{ text: 'Open cluster', href: '/cluster' }} />
  {:else if join.error}
    <EmptyState
      kind="failed"
      title="The state of the new node could not be loaded."
      action={{ text: 'Retry', onChoose: join.reload }}
    >
      {join.error.message}
    </EmptyState>
  {:else if join.data === undefined}
    <LoadingRows waitingFor="the primary" />
  {:else if join.data && !isEditing}
    <JoinProgress
      join={join.data}
      takesOver={describePlace(join.data.weight)}
      onRetry={retry}
      onChangeAddress={changeAddress}
      onFinish={finish}
    />
  {:else if places.length === 0}
    <EmptyState
      title="No weight is free for another node."
      action={{ text: 'Change weights', href: '/cluster/weights' }}
    >
      The weights of the nodes are next to each other. Leave room between them, or below the lowest.
    </EmptyState>
  {:else}
    <div class="columns">
      <Form submitText="Add node" save={form.save} onSubmit={add} onCancel={() => closeTo('/cluster')}>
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
              On one that is in use, open Cluster, open its menu and choose “Allow this node to be joined”.
            </p>
          </li>
        </ol>
      </Section>
    </div>
  {/if}
</Page>

<style>
  ol {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding-left: 20px;
    list-style: decimal;
  }
</style>
