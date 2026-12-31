<!-- Turns what is typed into conditions, which are kept in the address. -->
<script lang="ts">
  import type { KnownClients } from '../../dns/clients'
  import { setQuery } from '../../routing.svelte'
  import Combobox, { type Chip, type Suggestion } from '../../ui/Combobox.svelte'
  import { getConditions, noConditions } from './conditions'
  import { periods, type Period } from './periods'
  import { resultNames, type ResultName } from './results'

  let { devices }: { devices: KnownClients['devices'] } = $props()

  let text = $state('')

  const typed = $derived(text.trim().toLowerCase())
  const chips = $derived(
    Object.entries(getConditions()).flatMap(([condition, value]): Chip[] =>
      value ? [{ id: condition, text: describe(condition, value), isName: condition === 'name' }] : [],
    ),
  )

  // The id of a suggestion is a condition with its value.
  const groups = $derived(
    [
      {
        title: 'Name',
        suggestions: typed ? [{ id: `name=${typed}`, text: 'Names with', name: typed }] : [],
      },
      {
        title: 'Client',
        suggestions: find(
          devices.map(({ name, address }) => ({
            id: `client=${address}`,
            text: name ?? address,
            detail: name && address,
          })),
        ),
      },
      {
        title: 'Result',
        suggestions: find(Object.entries(resultNames).map(([id, name]) => ({ id: `result=${id}`, text: name }))),
      },
      {
        title: 'Time',
        suggestions: find(Object.entries(periods).map(([id, { text }]) => ({ id: `since=${id}`, text }))),
      },
    ].filter((group) => group.suggestions.length > 0),
  )

  function describe(condition: string, value: string) {
    if (condition === 'result') return resultNames[value as ResultName]
    if (condition === 'list') return `Blocked by ${value}`
    if (condition === 'since') return periods[value as Period].text
    if (condition === 'client') return devices.find((device) => device.address === value)?.name ?? value
    return value
  }

  function find(suggestions: Suggestion[]) {
    return suggestions.filter(({ text, detail = '' }) => `${text} ${detail}`.toLowerCase().includes(typed))
  }

  function choose(id: string) {
    const end = id.indexOf('=')
    setQuery({ [id.slice(0, end)]: id.slice(end + 1) })
  }
</script>

<Combobox
  label="Filter"
  isLabelHidden
  icon="search"
  placeholder={chips.length > 0 ? 'Add a filter' : 'Filter by client, name or result'}
  bind:text
  {groups}
  {chips}
  onChoose={choose}
  onRemove={(id) => setQuery({ [id]: undefined })}
  onClear={() => setQuery(noConditions)}
/>
