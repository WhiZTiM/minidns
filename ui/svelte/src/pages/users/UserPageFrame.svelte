<!-- What the tabs for users and tokens share. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { ApiError } from '../../api/api'
  import { isAtLeast } from '../../api/session'
  import { getFrame } from '../../frame'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import type { Action } from '../../ui/types'

  interface Props {
    currentHref: string
    // Undefined while they load.
    userCount?: number
    tokenCount?: number
    error?: ApiError
    onRetry: () => void
    action: Action
    children: Snippet
  }
  let { currentHref, userCount, tokenCount, error, onRetry, action, children }: Props = $props()

  const frame = getFrame()
  const isAllowed = $derived(isAtLeast(frame.me, 'admin'))
</script>

<Page
  title="Users"
  description="Who can sign in, and what each of them may change."
  parents={[{ text: 'Settings', href: '/settings' }]}
  tabs={isAllowed
    ? [
        { text: 'Users', href: '/settings/users', count: userCount },
        { text: 'Tokens', href: '/settings/tokens', count: tokenCount },
      ]
    : []}
  {currentHref}
  action={isAllowed ? action : undefined}
>
  {#if !isAllowed}
    <EmptyState
      title="Only admins and root can see the users."
      action={{ text: 'Change your password', href: '/settings/password' }}
    />
  {:else if error}
    <EmptyState
      kind="failed"
      title="The users could not be loaded."
      action={{ text: 'Retry', onChoose: onRetry }}
    >
      {error.message}
    </EmptyState>
  {:else if userCount === undefined}
    <LoadingRows waitingFor="the primary" />
  {:else}
    {@render children()}
  {/if}
</Page>
