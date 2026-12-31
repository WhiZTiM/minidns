<script lang="ts">
  import { describeRefusal } from '../../api/api'
  import { isInConflict } from '../../api/cluster'
  import { deleteZone, saveZone, type LocalName, type Zone } from '../../api/zones'
  import { getFrame } from '../../frame'
  import { askBeforeLeaving, closeTo } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Section from '../../ui/Section.svelte'
  import Select from '../../ui/Select.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import type { Save } from '../../ui/types'
  import { getTtlOptions } from './ttl'

  interface Props {
    zone: Zone
    names: LocalName[]
    canChange: boolean
    onSaved: () => Promise<void>
  }
  let { zone, names, canChange, onSaved }: Props = $props()

  const frame = getFrame()

  // svelte-ignore state_referenced_locally
  let unlisted = $state(zone.unlisted)
  // svelte-ignore state_referenced_locally
  let ttl = $state(String(zone.ttl))
  let save = $state.raw<Save>()
  let isDeleting = $state(false)
  let deleteError = $state<string>()

  const hasChanges = $derived(unlisted !== zone.unlisted || ttl !== String(zone.ttl))
  const isUnsaved = $derived(hasChanges && (!save || save.kind === 'saved'))
  const nameCount = $derived(names.length === 1 ? '1 name' : `${names.length} names`)
  const whatDevicesGet = $derived(
    zone.unlisted === 'forward'
      ? 'Devices that ask for them will get the public answer, if there is one.'
      : 'Devices that ask for them will be told that they do not exist.',
  )

  const locked = $derived(names.find(({ name }) => isInConflict(frame.cluster, 'name', name)))

  askBeforeLeaving(() => hasChanges && zone.name)

  async function submit() {
    save = { kind: 'saving' }
    try {
      await saveZone({ ...zone, unlisted, ttl: Number(ttl) })
      await onSaved()
      save = { kind: 'saved' }
    } catch (error) {
      save = describeRefusal(error).save
    }
  }

  async function remove() {
    try {
      await deleteZone(zone.name)
    } catch (error) {
      deleteError = describeRefusal(error).save.text
      return
    }
    isDeleting = false
    unlisted = zone.unlisted
    ttl = String(zone.ttl)
    closeTo('/local-dns')
    showToast({ text: `Deleted the zone ${zone.name}.` })
  }
</script>

<Form
  submitText="Save"
  isReadOnly={!canChange}
  onSubmit={submit}
  save={isUnsaved ? { kind: 'changed' } : save}
  disabled={hasChanges || save ? !hasChanges : 'Nothing has changed.'}
>
  <RadioGroup
    label="A name in this zone that is not listed here"
    bind:value={unlisted}
    options={[
      { value: 'not_found', text: 'Does not exist' },
      { value: 'forward', text: 'Is looked up as usual' },
    ]}
  />
  <Select
    label="Devices remember an answer for"
    bind:value={ttl}
    options={getTtlOptions(zone.ttl)}
    hint="Used by names that do not set their own time."
  />
</Form>
{#if canChange}
  <Section title="Delete this zone">
    <div class="lines">
      <p class="secondary">
        {#if names.length > 0}Its {nameCount} go with it. {whatDevicesGet}{:else}It has no names.{/if}
      </p>
      <div>
        <Button
          disabled={locked && `Two nodes changed ${locked.name}. Choose under Cluster which version to keep first.`}
          onclick={() => (isDeleting = true)}
        >
          Delete zone
        </Button>
      </div>
    </div>
  </Section>
{/if}

{#if isDeleting}
  <Dialog
    title={names.length > 0 ? `Delete ${zone.name} and its ${nameCount}?` : `Delete ${zone.name}?`}
    action={{ text: names.length > 0 ? `Delete zone and ${nameCount}` : 'Delete zone', onChoose: remove }}
    onCancel={() => (isDeleting = false)}
    error={deleteError}
  >
    {#if names.length > 0}
      <p>{whatDevicesGet}</p>
      <ul class="rows">
        {#each names as { name } (name)}<li><code>{name}</code></li>{/each}
      </ul>
    {:else}
      <p>It has no names.</p>
    {/if}
  </Dialog>
{/if}
