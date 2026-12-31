<script lang="ts">
  import { removeNode, type ClusterNode } from '../../api/cluster'
  import { getFrame } from '../../frame'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { findNext } from './describe'

  interface Props {
    node: ClusterNode
    onRemoved: () => void
    onCancel: () => void
  }
  let { node, onRemoved, onCancel }: Props = $props()

  const frame = getFrame()

  const next = $derived(findNext(frame.cluster))
  const other = $derived(frame.cluster.nodes.find(({ name }) => name !== node.name))
</script>

<DeleteDialog
  title="Remove {node.name} from the cluster?"
  nameToType={node.name}
  actionText="Remove node"
  onDelete={() => removeNode(node.name)}
  onDeleted={onRemoved}
  {onCancel}
>
  <p>
    {node.name} stops answering for this cluster and gets no more changes from it. Devices that use only
    <code>{node.address}</code> as DNS server will have no DNS.
  </p>
  {#if node.name === frame.cluster.primary}
    <p>
      It is the primary. {#if next}{next.name} takes over, and changes are refused for about 10 seconds.
      {:else}No other node can take over now, so nothing can be changed until one can.{/if}
    </p>
  {/if}
  {#if node.name === frame.cluster.servedBy && other}
    <p>
      This page comes from {node.name}. To go on with the cluster afterwards, open {other.name} at
      <code>{other.address}</code>.
    </p>
  {/if}
  {#if node.silentMinutes !== undefined}
    <p>It cannot be reached now. Changes that were made on it and have not reached the others are lost.</p>
  {/if}
  <p>It still knows the cluster key. If it was lost or stolen, change the key on the other nodes.</p>
</DeleteDialog>
