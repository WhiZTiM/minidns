<script lang="ts">
  import EmptyState from '../ui/EmptyState.svelte'
  import Page from '../ui/Page.svelte'
</script>

<Page title="Page not found">
  <EmptyState title="There is no page at this address." action={{ text: 'Open the dashboard', href: '/' }} />
</Page>
