<script lang="ts">
  import Checkbox from '../src/ui/Checkbox.svelte'
  import Disclosure from '../src/ui/Disclosure.svelte'
  import Form from '../src/ui/Form.svelte'
  import RadioGroup from '../src/ui/RadioGroup.svelte'
  import SaveState from '../src/ui/SaveState.svelte'
  import Select from '../src/ui/Select.svelte'
  import TextField from '../src/ui/TextField.svelte'
  import type { Save } from '../src/ui/types'
  import Specimen from './Specimen.svelte'

  let name = $state('')
  let isUsed = $state(true)
  let appliesTo = $state('everyone')
  let kind = $state('')
  let time = $state('300')
  let isMissing = $state(false)
  let isDisabled = $state(false)
  let save = $state<Save>()
  let submitCount = $state(0)

  const saves: Save[] = [
    { kind: 'changed' },
    { kind: 'saving' },
    { kind: 'saved' },
    { kind: 'saved', text: 'Saved. Watching DNS for 60 seconds.' },
    { kind: 'behind', text: 'Saved. nas-1 has not applied it yet.' },
    { kind: 'refused', text: 'Not saved: the cluster is choosing a primary. What you typed is kept.' },
  ]

  function submit() {
    submitCount++
    isMissing = !name
    save = { kind: isMissing ? 'refused' : 'saved' }
  }
</script>

<Specimen title="Form">
  <Form
    submitText="Add list"
    onSubmit={submit}
    onCancel={() => (save = undefined)}
    {save}
    disabled={isDisabled ? 'The cluster is choosing a primary.' : undefined}
  >
    <TextField label="List name" bind:value={name} error={isMissing ? 'Give the list a name.' : undefined} />
    <Checkbox label="Saving is not possible" bind:checked={isDisabled} />
    {#snippet summary()}Sent {submitCount} times.{/snippet}
  </Form>
</Specimen>

<Specimen title="Form, read only">
  <Form submitText="Save" isReadOnly onSubmit={() => {}}>
    <TextField label="Name" value="Ads" />
    <RadioGroup label="Applies to" value="everyone" options={[{ value: 'everyone', text: 'Everyone' }]} />
    <Checkbox label="Use this list" checked />
  </Form>
</Specimen>

<Specimen title="Save states">
  <div class="lines">
    {#each saves as state, index (index)}<div><SaveState save={state} /></div>{/each}
  </div>
</Specimen>

<Specimen title="Checkbox">
  <div>
    <Checkbox
      label="Use this list"
      bind:checked={isUsed}
      hint="When this is off, its names are no longer blocked. The list is kept."
    />
    <Checkbox label="Update this list every day" checked={false} />
    <Checkbox label="Set in the configuration file" checked disabled />
  </div>
</Specimen>

<Specimen title="RadioGroup">
  <RadioGroup
    label="Applies to"
    bind:value={appliesTo}
    options={[
      { value: 'everyone', text: 'Everyone' },
      { value: 'some', text: 'Only some clients', hint: 'Then choose them below.' },
    ]}
  />
  <RadioGroup
    label="Kind of zone"
    bind:value={kind}
    options={[
      { value: 'own', text: 'Only minidns knows its names' },
      { value: 'public', text: 'It also exists on the internet' },
    ]}
    error={kind ? undefined : 'Choose one.'}
  />
</Specimen>

<Specimen title="Disclosure">
  <div>
    <Disclosure title="More options" summary="Remembered for {time === '300' ? '5 minutes' : '1 hour'}">
      <Select
        label="Devices may remember the answer for"
        bind:value={time}
        options={[
          { value: '300', text: '5 minutes' },
          { value: '3600', text: '1 hour' },
        ]}
      />
    </Disclosure>
    <Disclosure title="Try it" summary="192.0.2.140, in Guests, gets answer 3" isOpen>
      It is the third answer.
    </Disclosure>
  </div>
</Specimen>
