<!-- A small form inside the form of the page, so it is not a form element of its own. -->
<script lang="ts">
  import { onMount } from 'svelte'
  import Button from '../ui/Button.svelte'
  import TextField from '../ui/TextField.svelte'
  import ClientPicker from './ClientPicker.svelte'
  import type { Client, KnownClients } from './clients'

  interface Props {
    initialName: string
    known: KnownClients
    // The names of other new groups.
    newNames: string[]
    onUse: (group: Client) => void
    onCancel: () => void
  }
  let { initialName, known, newNames, onUse, onCancel }: Props = $props()

  const id = $props.id()
  let frame: HTMLElement
  // svelte-ignore state_referenced_locally
  let name = $state(initialName)
  let addresses = $state<Client[]>([])
  let isChecked = $state(false)

  const isNameTaken = $derived(
    [...known.groups.map((group) => group.name), ...newNames].some(
      (taken) => taken.toLowerCase() === name.trim().toLowerCase(),
    ),
  )
  const nameError = $derived.by(() => {
    if (!name.trim()) return 'Give the group a name.'
    return isNameTaken ? `There is a group ${name.trim()} already.` : undefined
  })
  const addressError = $derived(addresses.length === 0 ? 'Add at least one address or device.' : undefined)

  onMount(() => frame.querySelector('input')?.focus())

  function useGroup() {
    isChecked = true
    if (nameError || addressError) return
    const prefixes = addresses.flatMap((client) => (client.kind === 'address' ? [client.prefix] : []))
    onUse({ kind: 'new group', name: name.trim(), prefixes })
  }

  // Enter would save the whole page. In the list of addresses it chooses, which is handled before.
  function useOnEnter(event: KeyboardEvent) {
    if (event.key !== 'Enter') return
    // The form of the page is sent by Ctrl+Enter from everywhere in it.
    event.stopPropagation()
    if (event.defaultPrevented || !(event.target instanceof HTMLInputElement)) return
    event.preventDefault()
    useGroup()
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div class="new-group related" role="group" aria-labelledby={id} bind:this={frame} onkeydown={useOnEnter}>
  <p class="title"><strong {id}>New group</strong><span class="small secondary">Made when you save</span></p>
  <TextField label="Name" bind:value={name} error={isChecked ? nameError : undefined} />
  <ClientPicker
    label="Addresses"
    isAddressesOnly
    bind:clients={addresses}
    {known}
    error={isChecked ? addressError : undefined}
  />
  <div class="row">
    <Button onclick={onCancel}>Cancel</Button>
    <Button onclick={useGroup}>Use this group</Button>
  </div>
</div>

<style>
  .new-group {
    padding: 2px 0 2px 16px;
    border-left: 2px solid var(--line-strong);
  }

  .title {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 2px 16px;
  }
</style>
