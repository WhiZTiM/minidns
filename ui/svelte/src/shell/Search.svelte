<!-- Leads to a name in Lookup, or to a client, group or list. -->
<script lang="ts">
  import { getBlocklists } from '../api/blocklists'
  import { getKnownClients } from '../api/clients'
  import { load } from '../api/load.svelte'
  import { readPrefix } from '../dns/addresses'
  import { formatCount } from '../format'
  import { go } from '../routing.svelte'
  import Combobox from '../ui/Combobox.svelte'

  let { placeholder }: { placeholder: string } = $props()

  const known = load(getKnownClients)
  const blocklists = load(getBlocklists)

  let text = $state('')

  // The id of a suggestion is the address that it opens.
  const typed = $derived(text.trim().toLowerCase())
  const isAddress = $derived(readPrefix(typed)?.addressCount === 1n)
  const groups = $derived(
    [
      {
        title: 'Name',
        suggestions: !isAddress && /^[a-z0-9*._-]+$/.test(typed)
          ? [{ id: `/lookup?name=${encodeURIComponent(typed)}`, text: 'Why? What happens to', name: typed }]
          : [],
      },
      {
        title: 'Client',
        suggestions: (known.data?.devices ?? [])
          .filter((device) => isFound(device.name, device.address))
          .map(({ name, address }) => ({ id: `/query-log?client=${address}`, text: name ?? address, detail: address })),
      },
      {
        title: 'Group',
        suggestions: (known.data?.groups ?? [])
          .filter((group) => isFound(group.name))
          .map(({ id, name, deviceCount }) => ({
            id: `/client-groups/${id}`,
            text: name,
            detail: `${deviceCount} devices`,
          })),
      },
      {
        title: 'Blocklist',
        suggestions: (blocklists.data?.lists ?? [])
          .filter((list) => isFound(list.name))
          .map(({ id, name, names }) => ({
            id: `/blocklists/${id}`,
            text: name,
            detail: `${formatCount(names)} names`,
          })),
      },
    ].filter((group) => group.suggestions.length > 0),
  )

  function isFound(...texts: (string | undefined)[]) {
    return typed !== '' && texts.some((other) => other?.toLowerCase().includes(typed))
  }

  function open(href: string) {
    text = ''
    go(href)
  }
</script>

<Combobox label="Search" isLabelHidden icon="search" {placeholder} bind:text {groups} onChoose={open} />
