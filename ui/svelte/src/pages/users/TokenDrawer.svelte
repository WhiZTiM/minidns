<!-- A token cannot be changed, only revoked. -->
<script lang="ts">
  import { revokeToken, type Token } from '../../api/users'
  import { formatAge } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { describeExpiry } from './describeExpiry'
  import TokenRole from './TokenRole.svelte'

  let { token, onRevoked, onClose }: { token: Token; onRevoked: () => void; onClose: () => void } = $props()

  let isRevoking = $state(false)
</script>

{#snippet lastRow()}
  <Button kind="danger" onclick={() => (isRevoking = true)}>Revoke token</Button>
  <Button onclick={onClose}>Close</Button>
{/snippet}

<Drawer kicker="Token" title={token.name} {onClose} {lastRow}>
  <dl class="facts">
    <div><dt>Acts as</dt><dd><TokenRole {token} /></dd></div>
    <div><dt>Expires</dt><dd>{describeExpiry(token)}</dd></div>
    <div><dt>Last used</dt><dd>{token.lastUsed ? formatAge(token.lastUsed) : 'Not yet'}</dd></div>
  </dl>
  <p class="secondary">A token cannot be changed. For another role or time, add a new one and revoke this one.</p>
</Drawer>

{#if isRevoking}
  <DeleteDialog
    title="Revoke the token for {token.name}?"
    actionText="Revoke token"
    onDelete={() => revokeToken(token.id)}
    onDeleted={onRevoked}
    onCancel={() => (isRevoking = false)}
  >
    <p>What uses it can no longer reach minidns. This cannot be undone, but you can make a new token.</p>
  </DeleteDialog>
{/if}
