<script lang="ts">
  import { checkPrefixes, type PrefixCheck } from '../../api/clientGroups'
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import ClientPicker from '../../dns/ClientPicker.svelte'
  import type { FormState } from '../../formState.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { groupOverlaps } from './describe'
  import { getPrefixes, type GroupValues } from './groupForm'

  interface Props {
    form: FormState<GroupValues>
    // Left out for a new group.
    id?: string
  }
  let { form, id }: Props = $props()

  const known = load(getKnownClients)
  const check = load<PrefixCheck>(() => checkPrefixes(getPrefixes(form.values), id))
  const overlaps = $derived(groupOverlaps(check.data?.overlaps ?? []))
</script>

<TextField label="Name" placeholder="Guests" bind:value={form.values.name} error={form.errors.name} />
<div class="lines">
  <ClientPicker
    label="Devices and addresses"
    isAddressesOnly
    placeholder="Add a device or address"
    hint="A device seen recently, one address, or a range such as 192.0.2.64/26."
    bind:clients={form.values.clients}
    bind:hasUnchosenText={form.hasUnchosenText}
    known={known.data ?? { groups: [], devices: [] }}
    error={form.errors.clients}
  />
  <div class="lines small" role="status">
    {#each overlaps as { group, prefixes } (group.id)}
      <Status kind="warn">
        {#each prefixes as prefix, index (prefix)}
          {index === 0 ? '' : index === prefixes.length - 1 ? ' and ' : ', '}<code>{prefix}</code>
        {/each}
        {prefixes.length === 1 ? 'is' : 'are'} also in <a href="/client-groups/{group.id}">{group.name}</a>. What
        applies to {group.name} applies to {prefixes.length === 1 ? 'it' : 'them'} as well.
      </Status>
    {/each}
    {#if check.data?.isIPv6Missing}
      <Status kind="warn">
        Devices of this group also ask over IPv6, and it has only IPv4 addresses. Those queries get what applies to
        everyone. Add the IPv6 range too.
      </Status>
    {/if}
  </div>
</div>
