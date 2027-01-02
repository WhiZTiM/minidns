<script lang="ts">
  import Combobox from '../src/ui/Combobox.svelte'
  import MultiSelect from '../src/ui/MultiSelect.svelte'
  import Select from '../src/ui/Select.svelte'
  import TextField from '../src/ui/TextField.svelte'
  import { longName } from './data'
  import Specimen from './Specimen.svelte'

  let name = $state('nas.home.example.com')
  let address = $state('192.0.2.300')
  let password = $state('correct horse battery staple')
  let search = $state('')

  let group = $state('default')
  let range = $state('24h')
  const upstreamGroups = [
    { value: 'default', text: 'Default', detail: '2 resolvers' },
    { value: 'family', text: 'Family filter', detail: '1 resolver' },
    { value: 'vpn', text: 'VPN resolver', detail: '1 resolver' },
  ]
  const ranges = [
    { value: '24h', text: 'Last 24 hours' },
    { value: '7d', text: 'Last 7 days' },
  ]

  let nodes = $state<string[]>([])
  const nodeNames = ['pi-1', 'pi-2', 'nas-1']

  let client = $state('')
  const recentClients = [
    { title: 'Seen recently', suggestions: [{ id: '192.0.2.70', text: 'Living room TV', detail: '192.0.2.70' }] },
  ]
  let filterText = $state('')
  let filters = $state(['Blocked', 'Living room TV'])
  const allFilters = ['Blocked', 'Allowed', 'Living room TV', 'Kitchen tablet', 'Last hour']
  const filterGroups = $derived(
    [
      {
        title: 'Filters',
        suggestions: allFilters
          .filter((filter) => !filters.includes(filter) && filter.toLowerCase().includes(filterText.toLowerCase()))
          .map((filter) => ({ id: filter, text: filter })),
      },
    ].filter((filterGroup) => filterGroup.suggestions.length > 0),
  )
</script>

{#snippet addressError()}<code>192.0.2.300</code> is not an address. The last number can be 255 at most.{/snippet}

<Specimen title="TextField">
  <TextField label="Name" isName bind:value={name} hint="Names and addresses are set in monospace." />
  <TextField label="Address" isName bind:value={address} error={addressError} hint="For all nodes." />
  <TextField label="Password" type="password" bind:value={password} hint="At least 12 characters." />
  <TextField label="Search" isLabelHidden type="search" placeholder="Search these names" bind:value={search} />
  <TextField label="Port" value="53" disabled hint="Set in the configuration file." />
</Specimen>

<Specimen title="Select">
  <form id="select-form">
    <Select label="Upstream group" name="group" bind:value={group} options={upstreamGroups} />
  </form>
  <Select label="Zone" value="long" options={[{ value: 'long', text: longName }]} error="This zone was deleted." />
  <Select label="Node" value="pi-1" options={[{ value: 'pi-1', text: 'pi-1' }]} disabled />
  <div class="row"><Select label="Range" isCompact bind:value={range} options={ranges} /></div>
  <div class="row"><Select label="Long" isCompact value="long" options={[{ value: 'long', text: longName }]} /></div>
</Specimen>

<Specimen title="MultiSelect">
  <div class="row"><MultiSelect label="Nodes" unit="nodes" bind:value={nodes} options={nodeNames} /></div>
  <div class="row">
    <MultiSelect label="Zones" unit="zones" value={[longName]} options={[longName, 'example.com']} />
  </div>
</Specimen>

<Specimen title="Combobox">
  <Combobox
    label="Filter queries"
    isLabelHidden
    icon="search"
    placeholder="Add a filter"
    bind:text={filterText}
    groups={filterGroups}
    chips={filters.map((filter) => ({ id: filter, text: filter }))}
    onChoose={(id) => (filters = [...filters, id])}
    onRemove={(id) => (filters = filters.filter((filter) => filter !== id))}
    onClear={() => (filters = [])}
  />
  <Combobox
    label="As client"
    isName
    bind:text={client}
    groups={client ? [] : recentClients}
    onChoose={(address) => (client = address)}
  />
  <Combobox
    label="Not for you"
    text=""
    groups={[]}
    chips={[{ id: 'kids', text: 'Kids' }]}
    onChoose={() => {}}
    onRemove={() => {}}
    disabled
  />
</Specimen>
