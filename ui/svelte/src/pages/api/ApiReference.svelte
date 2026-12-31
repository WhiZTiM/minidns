<!-- The operations in a table, with a drawer for each. -->
<script lang="ts">
  import { descriptionHref, getApiDescription } from '../../api/apiDescription'
  import { load } from '../../api/load.svelte'
  import { closeTo } from '../../routing.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { findUnsupported } from './description'
  import Markdown from './Markdown.svelte'
  import OperationDetail from './OperationDetail.svelte'
  import { groupOperations, isFound, listOperations, type ListedOperation, type OperationGroup } from './operations'

  let { id }: { id?: string } = $props()

  const loaded = load(getApiDescription)

  let words = $state('')

  const description = $derived(loaded.data)
  const operations = $derived(description && listOperations(description))
  const groups = $derived(
    description &&
      operations &&
      groupOperations(
        description,
        operations.filter((operation) => isFound(operation, words)),
      ),
  )
  const opened = $derived(operations?.find((operation) => operation.id === id))
  const unsupported = $derived(description ? findUnsupported(description) : [])

  const columns: Column<ListedOperation>[] = [
    { title: 'Operation', cell: address, width: 50, phone: 'title' },
    { title: 'What it does', cell: summary, phone: 'second' },
  ]

  function close() {
    closeTo('/api-reference')
  }
</script>

{#snippet address({ method, path }: ListedOperation)}<code><strong>{method}</strong> {path}</code>{/snippet}
{#snippet summary({ summary, isPlanned }: ListedOperation)}
  {summary}{#if isPlanned}<span class="caption">, planned</span>{/if}
{/snippet}
{#snippet groupNote(group: OperationGroup)}{group.description}{/snippet}

{#if loaded.error}
  <EmptyState
    kind="failed"
    title="The description of the API could not be loaded."
    action={{ text: 'Retry', onChoose: loaded.reload }}
  >
    {loaded.error.message}
  </EmptyState>
{:else if !description || !groups}
  <LoadingRows waitingFor="the server" />
{:else}
  <div class="stack">
    <div class="lines about">
      {#if description.info.description}<Markdown text={description.info.description} />{/if}
      <p class="secondary">
        Version {description.info.version}{#if description.info.license}, licence {description.info.license.name}{/if}.
        {#if description.servers?.[0]}All paths start with <code>{description.servers[0].url}</code>.{/if}
        <!-- Without "download" the UI would look for a page at this address. -->
        <a href={descriptionHref} download="minidns-openapi.json">Download the description</a>
      </p>
      {#if unsupported.length > 0}
        <Status kind="warn" detail={unsupported.slice(0, 10).join(', ')}>
          The description says more than this page can show. The download has all of it.
        </Status>
      {/if}
    </div>
    <div class="search">
      <TextField label="Find an operation" type="search" placeholder="A path, method or word" bind:value={words} />
    </div>
    {#if groups.length === 0}
      <EmptyState
        kind="filtered"
        title={words ? 'No operation has these words.' : 'The server has no operations.'}
        action={words ? { text: 'Show all', onChoose: () => (words = '') } : undefined}
      />
    {:else}
      <Table
        label="Operations"
        {columns}
        {groups}
        {groupNote}
        getKey={(operation) => operation.id}
        detailHref={(operation) => `/api-reference/${encodeURIComponent(operation.id)}`}
      />
    {/if}
  </div>

  {#if opened}
    {#key opened.id}
      <Drawer
        kicker={opened.isPlanned ? 'Planned operation' : 'Operation'}
        title={opened.summary || opened.path}
        isWide
        onClose={close}
      >
        <svelte:boundary>
          <OperationDetail {description} operation={opened} />
          {#snippet failed(error)}
            <EmptyState kind="failed" title="The description of this operation is wrong.">
              {error instanceof Error ? error.message : ''}
            </EmptyState>
          {/snippet}
        </svelte:boundary>
      </Drawer>
    {/key}
  {:else if id}
    <Drawer title="There is no such operation" onClose={close}>
      <EmptyState title="The address is wrong, or this version of the server does not have it." />
    </Drawer>
  {/if}
{/if}

<style>
  .about {
    max-width: 640px;
  }

  .search {
    max-width: 360px;
  }
</style>
