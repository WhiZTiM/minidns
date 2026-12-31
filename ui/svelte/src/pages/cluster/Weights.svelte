<script lang="ts">
  import { untrack } from 'svelte'
  import { canBePrimary, getByWeight, saveWeights, type Cluster } from '../../api/cluster'
  import { FormState } from '../../formState.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    cluster: Cluster
    onSaved: () => void
    onClose: () => void
  }
  let { cluster, onSaved, onClose }: Props = $props()

  // The weight of each node, as it is typed.
  const form = new FormState<Record<string, string>>(
    untrack(() => Object.fromEntries(cluster.nodes.map(({ name, weight }) => [name, String(weight)]))),
  )

  const isValid = $derived(Object.values(form.values).every(isWeight))
  const next = $derived.by(() => {
    const nodes = cluster.nodes.map((node) => ({ ...node, weight: Number(form.values[node.name]) }))
    return getByWeight(nodes).find(canBePrimary)?.name
  })

  function isWeight(text: string) {
    return /^[1-9]\d{0,3}$/.test(text)
  }

  async function save() {
    if (!form.hasChanges) return onClose()
    const isSaved = await form.send((values) =>
      saveWeights(Object.fromEntries(Object.entries(values).map(([name, weight]) => [name, Number(weight)]))),
    )
    if (isSaved) onSaved()
  }
</script>

<Drawer title="Weights" hasChanges={form.hasChanges} {onClose}>
  <p class="secondary">Of the nodes that are able, the one with the highest weight is the primary.</p>
  <Form
    submitText="Save weights"
    save={form.save}
    disabled={!isValid && 'Correct the marked fields.'}
    onSubmit={save}
    onCancel={onClose}
  >
    {#each Object.keys(form.values) as name (name)}
      <TextField
        label={name}
        inputmode="numeric"
        autocomplete="off"
        bind:value={form.values[name]}
        error={isWeight(form.values[name]) ? undefined : 'Type a whole number from 1 to 9999.'}
      />
    {/each}
    <div class="small" role="status">
      {#if isValid && next && next !== cluster.primary}
        <Status kind="warn">{next} becomes the primary. Changes are refused for about 10 seconds.</Status>
      {:else if isValid && next}{next} stays the primary.{/if}
    </div>
  </Form>
</Drawer>
