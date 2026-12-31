<script lang="ts">
  import ClientPicker from '../src/dns/ClientPicker.svelte'
  import type { Client } from '../src/dns/clients'
  import { known, longName } from './data'
  import Specimen from './Specimen.svelte'

  let clients = $state<Client[]>([{ kind: 'group', id: 'kids', name: 'Kids' }])
  let addresses = $state<Client[]>([])
  let many = $state<Client[]>([
    { kind: 'group', id: 'kids', name: 'Kids' },
    { kind: 'group', id: 'tvs', name: 'TVs' },
    { kind: 'address', prefix: '192.0.2.128/26' },
    { kind: 'address', prefix: '2001:db8:85a3:8d3:1319:8a2e:370:7348' },
    { kind: 'address', prefix: '192.0.2.99', name: longName },
  ])
</script>

<Specimen title="ClientPicker">
  <ClientPicker label="Clients" bind:clients {known} canMakeGroup hint="Any one of these is enough." />
  <ClientPicker label="Many clients" bind:clients={many} {known} />
  <ClientPicker label="Addresses" isAddressesOnly bind:clients={addresses} {known} error="Add at least one address." />
</Specimen>
