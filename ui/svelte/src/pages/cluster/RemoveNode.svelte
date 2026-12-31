<script lang="ts">
  import { removeNode, type ClusterNode } from '../../api/cluster'
  import DeleteDialog from '../DeleteDialog.svelte'

  interface Props {
    node: ClusterNode
    onRemoved: () => void
    onCancel: () => void
  }
  let { node, onRemoved, onCancel }: Props = $props()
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
  {#if node.silentMinutes !== undefined}
    <p>It cannot be reached now. Changes that were made on it and have not reached the others are lost.</p>
  {/if}
  <p>It still knows the cluster key. If it was lost or stolen, change the key on the other nodes.</p>
</DeleteDialog>
