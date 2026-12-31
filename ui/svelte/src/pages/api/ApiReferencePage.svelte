<!-- Shows the server's description of the API, and sends requests. Few people open it, so it is loaded only then. -->
<script lang="ts">
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'

  // The operation whose drawer is open.
  let { id }: { id?: string } = $props()

  const loading = import('./ApiReference.svelte')
</script>

<Page title="API reference" description="What programs can ask this server, and how.">
  {#await loading}
    <LoadingRows waitingFor="the server" />
  {:then { default: ApiReference }}
    <svelte:boundary>
      <ApiReference {id} />
      {#snippet failed()}
        <EmptyState kind="failed" title="The description of the API is damaged." />
      {/snippet}
    </svelte:boundary>
  {:catch}
    <EmptyState
      kind="failed"
      title="This page could not be loaded."
      action={{ text: 'Load it again', onChoose: () => location.reload() }}
    >
      The server does not answer, or it was updated since the UI was opened.
    </EmptyState>
  {/await}
</Page>
