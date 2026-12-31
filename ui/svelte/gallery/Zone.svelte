<!-- The head of a page with a path, a name as its title and tabs, as on the board zone. -->
<script lang="ts">
  import Page from '../src/ui/Page.svelte'
  import Table, { type Column } from '../src/ui/Table.svelte'

  const records = [
    { name: 'nas', clients: 'VPN, TVs, Guests, everyone else', answer: '192.0.2.10' },
    { name: 'printer', clients: 'Everyone', answer: '192.0.2.30' },
  ]
  const columns: Column<(typeof records)[number]>[] = [
    { title: 'Name', kind: 'name', text: (record) => record.name, width: 30, phone: 'title' },
    { title: 'Clients', text: (record) => record.clients, width: 40, phone: 'second' },
    { title: 'Answer', kind: 'name', text: (record) => record.answer, phone: 'title-end' },
  ]
</script>

<Page
  title="home.example.com"
  isName
  description="Names that are not listed here do not exist."
  parents={[{ text: 'Local DNS', href: '#local-dns' }]}
  tabs={[
    { text: 'Names', href: '#names', count: 4 },
    { text: 'Settings', href: '#settings' },
  ]}
  currentHref="#names"
  action={{ text: 'Add name', href: '#add' }}
>
  <Table label="Names" {columns} rows={records} getKey={(record) => record.name} />
</Page>
