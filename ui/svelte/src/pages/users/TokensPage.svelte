<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { getTokens, getUsers, type Token } from '../../api/users'
  import { formatAge } from '../../format'
  import { askBeforeLeaving, closeTo, route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import CopyText from '../../ui/CopyText.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import AddToken from './AddToken.svelte'
  import { describeExpiry } from './describeExpiry'
  import TokenDrawer from './TokenDrawer.svelte'
  import TokenRole from './TokenRole.svelte'
  import UserPageFrame from './UserPageFrame.svelte'

  // The token whose drawer is open.
  let { id }: { id?: string } = $props()

  const loaded = load(async () => {
    const [users, tokens] = await Promise.all([getUsers(), getTokens()])
    return { users, tokens }
  })

  // It is only here, and gone with the page.
  let added = $state.raw<{ name: string; secret: string }>()

  const tokens = $derived(loaded.data?.tokens)
  const openToken = $derived(tokens?.find((token) => token.id === id))

  const columns: Column<Token>[] = [
    { title: 'Token', text: ({ name }) => name, width: 26, phone: 'title' },
    { title: 'Acts as', cell: actsAs, width: 30, phone: 'second' },
    { title: 'Expires', text: describeExpiry, width: 18, phone: 'more' },
    { title: 'Last used', cell: lastUsed, phone: 'title-end' },
  ]

  askBeforeLeaving(() => added && `the token for ${added.name}, which is shown only now`)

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
    close()
    await loaded.reload()
    showToast({ text: 'Revoked the token.' })
  }
</script>

{#snippet actsAs(token: Token)}<TokenRole {token} />{/snippet}
{#snippet lastUsed(token: Token)}
  {#if token.lastUsed}{formatAge(token.lastUsed)}{:else}<span class="secondary">Not yet</span>{/if}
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
      getKey={(token) => token.id}
      detailHref={(token) => `/settings/tokens/${token.id}`}
      footer="A token lets a script do what its user could do, up to the role given to the token."
    />
  {/if}
</UserPageFrame>

{#if route.path === '/settings/add-token'}
  <AddToken onAdded={finishAdding} onClose={close} />
{:else if openToken}
  {#key openToken.id}
    <TokenDrawer token={openToken} onRevoked={finishRevoking} onClose={close} />
  {/key}
{:else if id && tokens}
  <Drawer title="This token is gone" onClose={close}>
    <EmptyState title="It was revoked, or the address is wrong." />
  </Drawer>
{/if}
