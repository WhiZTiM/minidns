<!-- What stands in a page while its data is not there. -->
<script lang="ts">
  import type { ApiError } from '../../api/api'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'

  let { what, error, onRetry }: { what: string; error?: ApiError; onRetry: () => void } = $props()
</script>

{#if error?.code === 'not_found'}
  <EmptyState title={error.message} action={{ text: 'Open Local DNS', href: '/local-dns' }} />
{:else if error}
  <EmptyState kind="failed" title="{what} could not be loaded." action={{ text: 'Retry', onChoose: onRetry }}>
    {error.message}
  </EmptyState>
{:else}
  <LoadingRows />
{/if}
