<script lang="ts">
  import type { Stats } from '../../api/stats'
  import { formatCount } from '../../format'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type Client = Stats['topClients'][number]

  let { clients }: { clients: Client[] } = $props()

  const columns: Column<Client>[] = [
    { title: 'Client', width: 46, phone: 'title', cell: name },
    { title: 'Address', width: 34, phone: 'second', cell: address },
    { title: 'Queries', kind: 'number', phone: 'title-end', cell: queries },
  ]
</script>

{#snippet name(client: Client)}<a class="quiet" href="/client-groups">{client.name}</a>{/snippet}
{#snippet address(client: Client)}<code class="secondary">{client.address}</code>{/snippet}
{#snippet queries(client: Client)}
  <a class="quiet" href="/query-log?client={client.address}">{formatCount(client.queries)}</a>
{/snippet}

<Section title="Busiest clients">
  {#snippet aside()}<a href="/client-groups">All clients</a>{/snippet}
  <Table label="Busiest clients" {columns} rows={clients} getKey={(client) => client.address} />
</Section>
