<script lang="ts">
  import Button from '../src/ui/Button.svelte'
  import EmptyState from '../src/ui/EmptyState.svelte'
  import Form from '../src/ui/Form.svelte'
  import Menu from '../src/ui/Menu.svelte'
  import Status from '../src/ui/Status.svelte'
  import Select from '../src/ui/Select.svelte'
  import { showToast } from '../src/ui/showToast.svelte'
  import Table, { type Column } from '../src/ui/Table.svelte'
  import TextField from '../src/ui/TextField.svelte'
  import {
    allowedNames,
    nodes,
    queries,
    resolverGroups,
    type AllowedName,
    type Node,
    type Query,
    type Resolver,
    type ResolverGroup,
  } from './data'
  import Specimen from './Specimen.svelte'

  const queryColumns: Column<Query>[] = [
    { title: 'Time', text: (query) => query.time, width: 10, phone: 'title-end' },
    { title: 'Client', text: (query) => query.client, width: 19, phone: 'second-end' },
    { title: 'Name', kind: 'name', text: (query) => query.name, width: 31, phone: 'title' },
    { title: 'Result', cell: result, width: 25, phone: 'second' },
    { title: 'Took', kind: 'number', text: (query) => query.took, phone: 'more' },
  ]

  let allowed = $state(allowedNames)
  const nameColumns: Column<AllowedName>[] = [
    { title: 'Name', cell: allowedName, width: 28, phone: 'title' },
    { title: 'Covers', text: (name) => name.covers, width: 22, phone: 'second' },
    { title: 'For', text: (name) => name.group, width: 12, phone: 'third' },
    { title: 'Added', text: (name) => name.added, width: 18, phone: 'more' },
    { title: 'Asked, 24 h', kind: 'number', text: (name) => name.asked, width: 10, phone: 'more' },
    { title: 'Actions', kind: 'action', cell: removeName },
  ]

  function remove(name: AllowedName) {
    const before = allowed
    allowed = allowed.filter((other) => other !== name)
    showToast({ text: `Removed ${name.name} from the allowed names.`, onUndo: () => (allowed = before) })
  }

  let edited = $state<string>()
  const resolverColumns: Column<Resolver>[] = [
    { title: 'Resolver', text: (resolver) => resolver.name, width: 24, phone: 'title' },
    { title: 'Address', kind: 'name', text: (resolver) => resolver.address, width: 30, phone: 'second' },
    { title: 'State', cell: resolverState, width: 22, phone: 'third' },
    { title: 'Answers in', kind: 'number', text: (resolver) => resolver.time, phone: 'title-end' },
    { title: 'Actions', kind: 'action', cell: editResolver },
  ]

  function closeResolver() {
    edited = undefined
  }

  const nodeColumns: Column<Node>[] = [
    { title: 'Node', kind: 'name', text: (node) => node.name, width: 13, phone: 'title' },
    { title: 'Role', text: (node) => node.role, width: 13, phone: 'title-end' },
    { title: 'Health', cell: health, width: 30, phone: 'second' },
    { title: 'Could it become primary?', text: (node) => node.successor, width: 26, phone: 'more' },
    { title: 'Version', text: (node) => node.version, phone: 'more' },
    { title: 'Actions', kind: 'action', cell: nodeMenu, phone: 'more' },
  ]

  let memory = $state([
    { node: 'pi-1', limit: 'auto', source: 'Same as all nodes' },
    { node: 'pi-2', limit: '16MB', source: 'Set for this node only' },
  ])
  type Memory = (typeof memory)[number]
  const limits = ['auto', '16MB', '64MB'].map((limit) => ({ value: limit, text: limit }))
  const memoryColumns: Column<Memory>[] = [
    { title: 'Node', kind: 'name', text: (entry) => entry.node, width: 30, phone: 'title' },
    { title: 'Memory for remembered answers', cell: limit, width: 40, phone: 'second' },
    { title: 'Comes from', text: (entry) => entry.source, phone: 'more' },
  ]
</script>

{#snippet limit(entry: Memory)}
  <Select label="Memory on {entry.node}" isCompact options={limits} bind:value={entry.limit} />
{/snippet}

{#snippet result(query: Query)}
  {#if query.mark}<Status kind={query.mark}>{query.result}</Status>{:else}{query.result}{/if}
{/snippet}
{#snippet health(node: Node)}<Status kind={node.mark}>{node.health}</Status>{/snippet}
{#snippet resolverState(resolver: Resolver)}<Status kind="ok">{resolver.state}</Status>{/snippet}
{#snippet groupNote(group: ResolverGroup)}{group.note}{/snippet}
{#snippet belowResolver(resolver: Resolver)}
  {#if resolver.caveat}
    <p class="small"><Status kind="warn">{resolver.caveat}</Status></p>
  {:else}
    <Form submitText="Save" cancelText="Discard" onSubmit={closeResolver} onCancel={closeResolver}>
      <TextField label="Address" isName value={resolver.address} />
    </Form>
  {/if}
{/snippet}
{#snippet editResolver(resolver: Resolver)}
  <Button look="link" onclick={() => (edited = resolver.name)}>Edit</Button>
{/snippet}
{#snippet allowedName(name: AllowedName)}<a class="quiet" href="#lookup"><code>{name.name}</code></a>{/snippet}
{#snippet removeName(name: AllowedName)}<Button look="link" onclick={() => remove(name)}>Remove</Button>{/snippet}
{#snippet nodeMenu(node: Node)}
  <Menu
    icon="more"
    look="borderless"
    aria-label="Actions for {node.name}"
    items={[
      { text: 'Allow this node to be joined', detail: 'for 10 minutes', onChoose: () => {} },
      { text: 'Remove from the cluster', onChoose: () => {} },
    ]}
  />
{/snippet}

<Specimen title="Table: a row opens its detail">
  <Table
    label="Queries"
    columns={queryColumns}
    rows={queries}
    getKey={(query) => query.id}
    detailHref={(query) => `#query-${query.id}`}
  />
</Specimen>

<Specimen title="Table: a row opens in place on a phone">
  {#if allowed.length > 0}
    <Table label="Allowed names" columns={nameColumns} rows={allowed} getKey={(name) => name.name} />
  {:else}
    <EmptyState title="No name is allowed by hand." action={{ text: 'Add name', href: '#add' }} />
  {/if}
  <Table label="Nodes" columns={nodeColumns} rows={nodes} getKey={(node) => node.name} />
</Specimen>

<Specimen title="Table: groups, and something under a row">
  <Table
    label="Resolvers"
    columns={resolverColumns}
    groups={resolverGroups}
    getKey={(resolver) => resolver.name}
    {groupNote}
    groupLink={() => ({ text: 'Edit group', href: '#group' })}
    hasBelow={(resolver) => resolver.caveat !== undefined || resolver.name === edited}
    below={belowResolver}
    footer="The 3 newest of 42."
    loadMore={{ text: 'Show all 42', onChoose: () => {} }}
  />
</Specimen>

<Specimen title="Table: a field in a row">
  <Table label="Memory" columns={memoryColumns} rows={memory} getKey={(entry) => entry.node} />
</Specimen>

<Specimen title="Table: loading">
  <Table
    label="Loading queries"
    columns={queryColumns}
    rows={undefined}
    getKey={(query) => query.id}
    waitingFor="pi-1"
  />
</Specimen>
