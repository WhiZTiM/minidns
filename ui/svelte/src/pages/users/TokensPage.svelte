<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { getTokens, getUsers, revokeToken, type Token } from '../../api/users'
  import { formatAge } from '../../format'
  import { askBeforeLeaving, closeTo, route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import CopyText from '../../ui/CopyText.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import AddToken from './AddToken.svelte'
  import UserPageFrame from './UserPageFrame.svelte'

  const loaded = load(async () => {
    const [users, tokens] = await Promise.all([getUsers(), getTokens()])
    return { users, tokens }
  })
  const day = new Intl.DateTimeFormat('en-GB', { dateStyle: 'long' })

  // It is only here, and gone with the page.
  let added = $state.raw<{ name: string; secret: string }>()
  let revoked = $state.raw<Token>()

  const tokens = $derived(loaded.data?.tokens)

  const columns: Column<Token>[] = [
    { title: 'Token', text: ({ name }) => name, width: 26, phone: 'title' },
    { title: 'Acts as', cell: actsAs, width: 30, phone: 'second' },
    { title: 'Expires', text: describeExpiry, width: 18, phone: 'more' },
    { title: 'Last used', cell: lastUsed, phone: 'title-end' },
    { title: 'Revoke', kind: 'action', cell: revoke, width: 9 },
  ]

  askBeforeLeaving(() => added && `the token for ${added.name}, which is shown only now`)

  function describeExpiry({ expiresAt }: Token) {
    return expiresAt ? day.format(expiresAt) : 'Never'
  }

  function close() {
    closeTo('/settings/tokens')
  }

  async function finishAdding(name: string, secret: string) {
    close()
    await loaded.reload()
    // After closing, or that would ask whether to leave it.
    added = { name, secret }
  }

  async function finishRevoking() {
    await loaded.reload()
    showToast({ text: 'Revoked the token.' })
  }
</script>

{#snippet actsAs({ user, role }: Token)}
  <code>{user}</code> <span class="secondary">as {role === 'viewer' ? 'a' : 'an'} {role}</span>
{/snippet}
{#snippet lastUsed(token: Token)}
  {#if token.lastUsed}{formatAge(token.lastUsed)}{:else}<span class="secondary">Not yet</span>{/if}
{/snippet}
{#snippet revoke(token: Token)}
  <Button look="link" aria-label="Revoke {token.name}" onclick={() => (revoked = token)}>Revoke</Button>
{/snippet}
{#snippet copyActions()}
  <div class="stack">
    <CopyText label="Token" text={added!.secret} />
    <div><Button onclick={() => (added = undefined)}>I have copied it</Button></div>
  </div>
{/snippet}

<UserPageFrame
  currentHref="/settings/tokens"
  userCount={loaded.data?.users.length}
  tokenCount={tokens?.length}
  error={loaded.error}
  onRetry={loaded.reload}
  action={{ text: 'Add token', href: '/settings/add-token' }}
>
  {#if added}
    <Verdict kind="warn" title="Copy the token for {added.name} now." actions={copyActions}>
      It is shown this once. minidns keeps no copy that can be read, so a lost token is replaced by making a new one.
    </Verdict>
  {/if}
  {#if tokens?.length === 0}
    <EmptyState title="There are no tokens.">
      A token lets a script do what its user could do, up to the role given to the token.
    </EmptyState>
  {:else}
    <Table
      label="Tokens"
      {columns}
      rows={tokens}
      getKey={({ id }) => id}
      footer="A token lets a script do what its user could do, up to the role given to the token."
    />
  {/if}
</UserPageFrame>

{#if route.path === '/settings/add-token'}
  <AddToken onAdded={finishAdding} onClose={close} />
{/if}
{#if revoked}
  {const { id, name } = $derived(revoked)}
  <DeleteDialog
    title="Revoke the token for {name}?"
    actionText="Revoke token"
    onDelete={() => revokeToken(id)}
    onDeleted={finishRevoking}
    onCancel={() => (revoked = undefined)}
  >
    <p>What uses it can no longer reach minidns. This cannot be undone, but you can make a new token.</p>
  </DeleteDialog>
{/if}
