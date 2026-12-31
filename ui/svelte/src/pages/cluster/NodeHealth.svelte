<!-- How a node is doing. The table and the drawer use it. -->
<script lang="ts">
  import type { ClusterNode } from '../../api/cluster'
  import { formatMinutes } from '../../format'
  import Status from '../../ui/Status.svelte'

  let { node }: { node: ClusterNode } = $props()
</script>

{#if node.silentMinutes !== undefined}
  <Status kind="bad"><strong>No answer for {formatMinutes(node.silentMinutes)}</strong></Status>
{:else if node.setBack}<Status kind="warn"><strong>Answering, with its last working settings</strong></Status>
{:else}<Status kind="ok">Answering</Status>{/if}
