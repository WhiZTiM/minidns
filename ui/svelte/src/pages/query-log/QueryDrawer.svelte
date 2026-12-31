<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { getQuery } from '../../api/querylog'
  import { formatTimeWithSeconds } from '../../format'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import WhyName from '../WhyName.svelte'

  let { id, onClose }: { id: string; onClose: () => void } = $props()

  const query = load(async () => (await getQuery(id)) ?? 'gone')
</script>

{#if query.data === 'gone'}
  <Drawer title="This query is gone" {onClose}>
    <EmptyState title="The node remembers only the newest queries.">Lookup says what happens to a name now.</EmptyState>
  </Drawer>
{:else if query.data}
  <WhyName
    name={query.data.name}
    client={query.data.client.address}
    recorded={query.data.explained}
    asked="at {formatTimeWithSeconds(query.data.time)} on {query.data.node}, when the device asked for an address"
    {onClose}
  />
{:else if query.error}
  <Drawer title="Why?" {onClose}>
    <EmptyState kind="failed" title="This could not be loaded." action={{ text: 'Retry', onChoose: query.reload }}>
      {query.error.message}
    </EmptyState>
  </Drawer>
{/if}
