<script lang="ts">
  import { ApiError } from '../../api/api'
  import { confirmKeptRoot } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import { getTokens, getUsers, type User } from '../../api/users'
  import { formatAge } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import AddUser from './AddUser.svelte'
  import EditUser from './EditUser.svelte'
  import { canGrant, findRole } from './roles'
  import UserPageFrame from './UserPageFrame.svelte'

  // The user whose drawer is open.
  let { name }: { name?: string } = $props()

  const frame = getFrame()
  const loaded = load(async () => {
    const [users, tokens] = await Promise.all([getUsers(), getTokens()])
    return { users, tokens }
  })

  const users = $derived(loaded.data?.users)
  const openUser = $derived(users?.find((user) => user.name === name))
  const keptRoot = $derived(frame.cluster.keptRoot)

  const columns: Column<User>[] = [
    { title: 'User', cell: userName, width: 22, phone: 'title' },
    { title: 'Role', cell: role, width: 46, phone: 'second' },
    { title: 'Last signed in', cell: lastSignIn, phone: 'title-end' },
    { title: 'Change', kind: 'action', cell: edit, width: 8 },
  ]

  function close() {
    closeTo('/settings/users')
  }

  async function finish(text: string) {
    close()
    // It may have been the role of the person who is here.
    await Promise.all([loaded.reload(), frame.reload()])
    showToast({ text })
  }

  async function confirmRoot() {
    try {
      await confirmKeptRoot()
      await frame.reload()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

{#snippet userName(user: User)}
  <code>{user.name}</code>
  {#if user.name === frame.me.name}<span class="caption">you</span>{/if}
{/snippet}
{#snippet role(user: User)}
  {const { text, short } = $derived(findRole(user.role))}
  {text}: <span class="secondary">{short}</span>
{/snippet}
{#snippet lastSignIn(user: User)}
  {#if user.lastSignIn}{formatAge(user.lastSignIn)}{:else}<span class="secondary">Never</span>{/if}
{/snippet}
{#snippet edit(user: User)}
  {#if canGrant(frame.me, user.role)}<a href="/settings/users/{user.name}" aria-label="Edit {user.name}">Edit</a>{/if}
{/snippet}
{#snippet keptRootActions()}
  <div class="wide-buttons">
    <Button onclick={confirmRoot}>Keep {keptRoot} as root</Button>
    <Button href="/settings/users/{keptRoot}">Change {keptRoot}</Button>
  </div>
{/snippet}

<UserPageFrame
  currentHref="/settings/users"
  userCount={users?.length}
  tokenCount={loaded.data?.tokens.length}
  error={loaded.error}
  onRetry={loaded.reload}
  action={{ text: 'Add user', href: '/settings/add-user' }}
>
  {#if keptRoot && canGrant(frame.me, 'root')}
    <Verdict kind="warn" title="{keptRoot} was kept as root." actions={keptRootActions}>
      Two nodes changed the users while they were disconnected, and after the merge no root user was left. Someone may
      have removed {keptRoot} on purpose, so check that this is right.
    </Verdict>
  {/if}
  <Table label="Users" {columns} rows={users} getKey={(user) => user.name} />
</UserPageFrame>

{#if route.path === '/settings/add-user'}
  <AddUser onSaved={(added) => finish(`Added ${added}.`)} onClose={close} />
{:else if openUser && canGrant(frame.me, openUser.role)}
  {#key openUser.name}
    <EditUser user={openUser} users={users!} onDone={finish} onClose={close} />
  {/key}
{:else if name && users}
  <Drawer title={openUser ? openUser.name : 'This user is gone'} onClose={close}>
    <EmptyState
      title={openUser ? 'Only root can change an admin or a root user.' : 'It was deleted, or the address is wrong.'}
    />
  </Drawer>
{/if}
