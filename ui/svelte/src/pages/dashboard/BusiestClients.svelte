<script lang="ts">
  import { formatCount } from '../../format'
  import type { Dashboard } from '../../mockRedesign'
  import { pages } from '../../pageLinks'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type Client = Dashboard['topClients'][number]

  let { clients }: { clients: Client[] } = $props()

  const columns: Column<Client>[] = [
    { title: 'Client', width: 46, phone: 'title', cell: name },
    { title: 'Address', width: 34, phone: 'second', cell: address },
    { title: 'Queries', kind: 'number', phone: 'title-end', cell: queries },
  ]
</script>

{#snippet name(client: Client)}<a class="quiet" href={pages.clientGroups}>{client.name}</a>{/snippet}
{#snippet address(client: Client)}<code class="secondary">{client.address}</code>{/snippet}
{#snippet queries(client: Client)}
  <a class="quiet" href={pages.queryLog}>{formatCount(client.queries)}</a>
{/snippet}

<Section title="Busiest clients">
  {#snippet aside()}<a href={pages.clientGroups}>All clients</a>{/snippet}
  <Table label="Busiest clients" {columns} rows={clients} getKey={(client) => client.address} />
</Section>
