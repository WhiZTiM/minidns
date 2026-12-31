<!-- What a person sets when a list is added, and can change later. -->
<script lang="ts">
  import type { Blocklist, BlocklistSettings } from '../../api/blocklists'
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import ClientPicker from '../../dns/ClientPicker.svelte'
  import type { FormState } from '../../formState.svelte'
  import Checkbox from '../../ui/Checkbox.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    form: FormState<BlocklistSettings>
    // Left out for a new one.
    list?: Blocklist
    isReadOnly: boolean
  }
  let { form, list, isReadOnly }: Props = $props()

  const known = load(getKnownClients)

  const isMoved = $derived(list && form.values.address !== list.address)
  const addressError = $derived.by(() => {
    if (form.errors.address) return form.errors.address
    // Said until something else is typed.
    if (!list?.problem || isMoved) return undefined
    if (list.problem.kind === 'web page') {
      const cause = 'This address leads to a web page, not to a list of names.'
      return `${cause} Use the address of the text file itself. It often ends in .txt.`
    }
    return list.problem.kind === 'not found' ? 'This address cannot be found.' : undefined
  })
</script>

<TextField
  label="Address of the list"
  type="url"
  isName
  placeholder="https://lists.example.org/ads.txt"
  hint={isMoved
    ? 'The list is fetched from the new address after you save.'
    : 'It starts with https:// and leads to a text file with one name on each line.'}
  bind:value={form.values.address}
  error={addressError}
/>
<TextField
  label="Name"
  placeholder="Ads"
  hint={list ? undefined : 'The query log shows this name when the list blocks something.'}
  bind:value={form.values.name}
  error={form.errors.name}
/>
<RadioGroup
  label="Applies to"
  bind:value={form.values.appliesTo}
  options={[
    { value: 'everyone', text: 'Everyone' },
    { value: 'except', text: 'Everyone except some clients' },
    { value: 'only', text: 'Only some clients' },
  ]}
/>
{#if form.values.appliesTo !== 'everyone'}
  <ClientPicker
    label="Clients"
    bind:clients={form.values.clients}
    bind:hasUnchosenText={form.hasUnchosenText}
    known={known.data ?? { groups: [], devices: [] }}
    canMakeGroup
    hint={form.values.appliesTo === 'only'
      ? 'At least one. To apply the list to no one, turn it off.'
      : 'At least one.'}
    error={form.errors.clients}
  />
{/if}
<div class={{ related: isReadOnly }}>
  <Checkbox
    label="Update this list every day"
    bind:checked={form.values.isUpdatedDaily}
    hint="Otherwise only when you choose “Update now”."
  />
  {#if list}
    <Checkbox
      label="Use this list"
      bind:checked={form.values.isOn}
      hint="When this is off, its names are no longer blocked. The list is kept."
    />
  {/if}
</div>
<Disclosure
  title="More options"
  summary="Names on this list {form.values.kind === 'block' ? 'are blocked' : 'are allowed'}"
>
  <RadioGroup
    label="Names on this list"
    bind:value={form.values.kind}
    options={[
      { value: 'block', text: 'Are blocked' },
      { value: 'allow', text: 'Are allowed', hint: 'They are answered even when another list blocks them.' },
    ]}
  />
</Disclosure>
