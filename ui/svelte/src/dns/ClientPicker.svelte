<script lang="ts">
  import Combobox, { type Suggestion } from '../ui/Combobox.svelte'
  import type { Content } from '../ui/types'
  import { describeSize, readPrefix } from './addresses'
  import { getClientChip, type Client, type KnownClients } from './clients'
  import NewGroup from './NewGroup.svelte'

  interface Props {
    label: string
    clients: Client[]
    // Text that was typed but not chosen would be lost, so a form refuses to save while there is some.
    hasUnchosenText?: boolean
    known: KnownClients
    isAddressesOnly?: boolean
    canMakeGroup?: boolean
    placeholder?: string
    hint?: Content
    error?: Content
  }
  let {
    label,
    clients = $bindable(),
    hasUnchosenText = $bindable(),
    known,
    isAddressesOnly,
    canMakeGroup,
    placeholder = isAddressesOnly ? 'Address or device' : 'Add a group, device or address',
    hint,
    error,
  }: Props = $props()

  interface Choice extends Suggestion {
    client?: Client
  }

  const newGroupId = 'new group'
  const longestGroup = 20

  let field: Combobox
  let isFocused = false
  let isMouseDown = false
  let text = $state('')
  let isLeft = $state(false)
  let newGroupName = $state<string>()

  const typed = $derived(text.trim())
  const prefix = $derived(readPrefix(typed))
  const chips = $derived(clients.map(getClientChip))
  const newNames = $derived(clients.flatMap((client) => (client.kind === 'new group' ? [client.name] : [])))

  const groupChoices = $derived(
    offer(
      known.groups
        .filter((group) => !isAddressesOnly && isIncluded(group.name))
        .map((group) => ({
          id: `group ${group.id}`,
          text: group.name,
          detail: group.prefixes.length === 1 ? group.prefixes[0] : `${group.deviceCount} devices`,
          client: { kind: 'group', id: group.id, name: group.name },
        })),
    ),
  )

  const deviceChoices = $derived(
    offer(
      known.devices
        .filter((device) => isIncluded(device.name, device.address))
        .map((device) => ({
          id: device.address,
          text: device.name ?? '',
          name: device.name ? undefined : device.address,
          detail: device.name ? `${device.address}, ${device.lastSeen}` : device.lastSeen,
          client: { kind: 'address', prefix: device.address, name: device.name },
        })),
    ),
  )

  const sameGroups = $derived(
    known.groups.filter(
      (group) => !isAddressesOnly && prefix && group.prefixes.length === 1 && group.prefixes[0] === prefix.text,
    ),
  )

  const typedChoices = $derived.by(() => {
    if (!prefix || deviceChoices.some((device) => device.id === prefix.text)) return []
    return offer([
      ...sameGroups.map((group): Choice => ({
        id: `group ${group.id}`,
        text: `Use the group ${group.name}`,
        client: { kind: 'group', id: group.id, name: group.name },
      })),
      { id: prefix.text, text: 'Use', name: prefix.text, client: { kind: 'address', prefix: prefix.text } },
    ])
  })

  const typedTitle = $derived.by(() => {
    if (!prefix) return ''
    const size = describeSize(prefix)
    return sameGroups.length > 0 ? `${size}, the same as the group ${sameGroups[0].name}` : `As typed, ${size}`
  })

  const newGroupChoices = $derived<Choice[]>(
    canMakeGroup && !prefix && newGroupName === undefined
      ? [{ id: newGroupId, text: typed ? `New group “${typed}”` : 'New group' }]
      : [],
  )

  const choices = $derived(
    [
      { title: 'Groups', suggestions: groupChoices },
      { title: 'Seen recently', suggestions: deviceChoices },
      { title: typedTitle, suggestions: typedChoices },
      { title: 'Or make one', suggestions: newGroupChoices },
    ].filter(({ suggestions }) => suggestions.length > 0),
  )

  const leftError = $derived.by(() => {
    if (!isLeft || !typed) return undefined
    return prefix
      ? `${prefix.text} is not added yet. Choose it from the list.`
      : `“${typed}” is not a known client or an address.`
  })

  $effect(() => {
    hasUnchosenText = typed !== ''
    return () => (hasUnchosenText = false)
  })

  function isIncluded(...texts: (string | undefined)[]) {
    return texts.some((text) => text?.toLowerCase().includes(typed.toLowerCase()))
  }

  function offer(all: Choice[]) {
    return all.filter((choice) => !chips.some((chip) => chip.id === choice.id)).slice(0, longestGroup)
  }

  function enter() {
    isFocused = true
    isLeft = false
  }

  function leave() {
    isFocused = false
    if (!isMouseDown) isLeft = true
  }

  // The error moves what is below the field, so it waits until what is being clicked has been clicked.
  function releaseMouse() {
    isMouseDown = false
    if (!isFocused) isLeft = true
  }

  function choose(id: string) {
    const client = choices.flatMap((group) => group.suggestions).find((choice) => choice.id === id)?.client
    if (client) clients = [...clients, client]
    else newGroupName = typed
  }
</script>

<!-- Not pointer events: after a tap, the field loses the focus only when they are over. -->
<svelte:document onmousedowncapture={() => (isMouseDown = true)} onmouseupcapture={releaseMouse} />

<div class="related">
  <Combobox
    bind:this={field}
    bind:text
    {label}
    {placeholder}
    {hint}
    error={leftError ?? error}
    groups={choices}
    {chips}
    onChoose={choose}
    onRemove={(id) => (clients = clients.filter((client) => getClientChip(client).id !== id))}
    onfocus={enter}
    onblur={leave}
  />
  {#if newGroupName !== undefined}
    <NewGroup
      initialName={newGroupName}
      {known}
      {newNames}
      onUse={(group) => {
        clients = [...clients, group]
        newGroupName = undefined
        field.focus()
      }}
      onCancel={() => {
        newGroupName = undefined
        field.focus()
      }}
    />
  {/if}
</div>
