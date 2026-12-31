<!-- The settings of a zone. -->
<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import { deleteZone, saveZone, type LocalName, type Zone } from '../../api/zones'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Select from '../../ui/Select.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { getTtlOptions } from './ttl'

  interface Props {
    zone: Zone
    names: LocalName[]
    isReadOnly: boolean
    onSaved: () => void
    onDeleted: () => void
    onClose: () => void
  }
  let { zone, names, isReadOnly, onSaved, onDeleted, onClose }: Props = $props()

  const frame = getFrame()
  // svelte-ignore state_referenced_locally
  const form = new FormState({ unlisted: zone.unlisted, ttl: String(zone.ttl) })
  let isDeleting = $state(false)

  const nameCount = $derived(names.length === 1 ? '1 name' : `${names.length} names`)
  const locked = $derived(names.find(({ name }) => isInConflict(frame.cluster, 'name', name)))

  async function save() {
    if (!form.hasChanges) return onClose()
    if (await form.send(({ unlisted, ttl }) => saveZone({ ...zone, unlisted, ttl: Number(ttl) }))) onSaved()
  }

  function finishDeleting() {
    form.finish()
    onDeleted()
  }
</script>

<Drawer kicker="Zone" title={zone.name} isName hasChanges={form.hasChanges} {onClose}>
  <Form
    submitText="Save"
    {isReadOnly}
    save={form.save}
    onSubmit={save}
    onCancel={onClose}
    other={{
      text: 'Delete zone',
      kind: 'danger',
      disabled: locked && `Two nodes changed ${locked.name}. Choose under Cluster which version to keep first.`,
      onChoose: () => (isDeleting = true),
    }}
  >
    <RadioGroup
      label="A name in this zone that is not listed here"
      bind:value={form.values.unlisted}
      options={[
        { value: 'not_found', text: 'Does not exist' },
        { value: 'forward', text: 'Is looked up as usual' },
      ]}
    />
    <Select
      label="Devices remember an answer for"
      bind:value={form.values.ttl}
      options={getTtlOptions(zone.ttl)}
      hint="Used by names that do not set their own time."
    />
  </Form>
</Drawer>

{#if isDeleting}
  <DeleteDialog
    title={names.length > 0 ? `Delete ${zone.name} and its ${nameCount}?` : `Delete ${zone.name}?`}
    actionText={names.length > 0 ? `Delete zone and ${nameCount}` : 'Delete zone'}
    onDelete={() => deleteZone(zone.name)}
    onDeleted={finishDeleting}
    onCancel={() => (isDeleting = false)}
  >
    {#if names.length > 0}
      <p>
        {zone.unlisted === 'forward'
          ? 'Devices that ask for them will get the public answer, if there is one.'
          : 'Devices that ask for them will be told that they do not exist.'}
      </p>
      <ul class="rows">
        {#each names as { name } (name)}<li><code>{name}</code></li>{/each}
      </ul>
    {:else}
      <p>It has no names.</p>
    {/if}
  </DeleteDialog>
{/if}
