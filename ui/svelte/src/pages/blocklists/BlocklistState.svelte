<!-- How a list is doing, in one line. The table and the drawer use it. The drawer also says what that means. -->
<script lang="ts">
  import type { Blocklist } from '../../api/blocklists'
  import { formatAge } from '../../format'
  import { isInModal } from '../../ui/modalContext'
  import Status from '../../ui/Status.svelte'
  import { hasProblem } from './describe'

  let { list }: { list: Blocklist } = $props()

  const isInDrawer = isInModal()
  const meaning = $derived.by(() => {
    if (!list.isOn) return 'Its names are not blocked.'
    if (!list.fetching) return undefined
    return list.updatedAt ? 'The old version is in use until then.' : 'Nothing is blocked by it yet.'
  })
</script>

{#if hasProblem(list)}
  <Status kind="warn">
    <strong>
      {#if list.problem?.kind === 'shrunk'}New version not used
      {:else if list.updatedAt}Last updated {formatAge(list.updatedAt)}
      {:else}Could not be fetched{/if}
    </strong>
  </Status>
{:else if list.isOn && !list.fetching}
  <Status kind="ok">Updated {formatAge(list.updatedAt!)}</Status>
{:else}
  <Status detail={isInDrawer ? meaning : undefined}>
    <span class="quiet-state">
      {#if !list.isOn}Off{:else}Being {list.updatedAt ? 'updated' : 'fetched'}{/if}
    </span>
  </Status>
{/if}

<style>
  /* Also dark on a phone, where the state of a list is grey. */
  .quiet-state {
    color: var(--text);
  }
</style>
