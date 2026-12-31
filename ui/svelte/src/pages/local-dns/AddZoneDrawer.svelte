<script lang="ts">
  import { describeRefusal } from '../../api/api'
  import { addZone, type Unlisted } from '../../api/zones'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import type { Save } from '../../ui/types'
  import { getDomainError, readName } from './names'
  import ZoneFields from './ZoneFields.svelte'

  let { onAdded, onClose }: { onAdded: (name: string) => void; onClose: () => void } = $props()

  let typedName = $state('')
  let unlisted = $state<Unlisted | ''>('')
  let takenName = $state<string>()
  let isChecked = $state(false)
  let save = $state.raw<Save>()

  const name = $derived(readName(typedName))
  const nameError = $derived(name === takenName ? 'This zone exists already.' : getDomainError(name))

  async function submit() {
    isChecked = true
    if (nameError || !unlisted) {
      save = { kind: 'refused' }
      return
    }
    save = { kind: 'saving' }
    try {
      await addZone({ name, unlisted, ttl: 300 })
      save = { kind: 'saved' }
      onAdded(name)
    } catch (error) {
      const refusal = describeRefusal(error)
      if (refusal.fields.name) takenName = name
      save = refusal.save
    }
  }
</script>

{#snippet summary()}
  {#if nameError}
    <p class="secondary">Nothing can be saved until “Zone” is {name ? 'corrected' : 'filled in'}.</p>
  {:else if unlisted}
    <strong class="caption only-wide">What will be saved</strong>
    <p>
      <code>{name}</code> will be a zone. Names that you do not list in it will
      {unlisted === 'forward' ? 'be looked up as usual' : 'not exist'}.
    </p>
  {:else}
    <p class="secondary">Nothing can be saved until you choose what happens to a name that is not listed.</p>
  {/if}
{/snippet}

<Drawer title="Add a zone" hasChanges={typedName !== '' && save?.kind !== 'saved'} {onClose}>
  <p class="secondary">A zone is a domain whose names you list yourself.</p>
  <Form submitText="Add zone" onSubmit={submit} onCancel={onClose} {save} {summary}>
    <ZoneFields bind:name={typedName} bind:unlisted nameError={isChecked ? nameError : undefined} {isChecked} />
  </Form>
</Drawer>
