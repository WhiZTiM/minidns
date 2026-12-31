<!-- What a person sets when a list is added, and can change later. -->
<script lang="ts">
  import type { BlocklistSettings } from '../../api/blocklists'
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import ClientPicker from '../../dns/ClientPicker.svelte'
  import Checkbox from '../../ui/Checkbox.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    settings: BlocklistSettings
    hasUnchosenText: boolean
    // By the names of the settings.
    errors: Record<string, string>
    nameHint?: string
    canTurnOff?: boolean
  }
  let { settings = $bindable(), hasUnchosenText = $bindable(), errors, nameHint, canTurnOff }: Props = $props()

  const known = load(getKnownClients)
</script>

<TextField label="Name" placeholder="Ads" hint={nameHint} bind:value={settings.name} error={errors.name} />
<RadioGroup
  label="Applies to"
  bind:value={settings.appliesTo}
  options={[
    { value: 'everyone', text: 'Everyone' },
    { value: 'except', text: 'Everyone except some clients' },
    { value: 'only', text: 'Only some clients' },
  ]}
/>
{#if settings.appliesTo !== 'everyone'}
  <ClientPicker
    label="Clients"
    bind:clients={settings.clients}
    bind:hasUnchosenText
    known={known.data ?? { groups: [], devices: [] }}
    canMakeGroup
    hint={settings.appliesTo === 'only' ? 'At least one. To apply the list to no one, turn it off.' : 'At least one.'}
    error={errors.clients}
  />
{/if}
<div>
  <Checkbox
    label="Update this list every day"
    bind:checked={settings.isUpdatedDaily}
    hint="Otherwise only when you choose “Update now”."
  />
  {#if canTurnOff}
    <Checkbox
      label="Use this list"
      bind:checked={settings.isOn}
      hint="When this is off, its names are no longer blocked. The list is kept."
    />
  {/if}
</div>
