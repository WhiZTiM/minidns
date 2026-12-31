<!-- Why a list could not be updated, and what can be done about it. The table and the drawer use it. -->
<script lang="ts">
  import type { Blocklist } from '../../api/blocklists'
  import Button from '../../ui/Button.svelte'
  import { isInModal } from '../../ui/modalContext'
  import { describeProblem } from './describe'

  interface Props {
    list: Blocklist
    // Left out for a person who may not change the list.
    onRefresh?: (acceptShrink?: boolean) => void
  }
  let { list, onRefresh }: Props = $props()

  // Which has the address among its fields.
  const isInDrawer = isInModal()
</script>

<div class="lines under-words small">
  <p class="secondary">{describeProblem(list)}</p>
  {#if onRefresh}
    <div class="actions">
      {#if list.problem?.kind === 'shrunk'}
        <Button look="link" onclick={() => onRefresh(true)}>Use the new version anyway</Button>
        <Button look="link" onclick={() => onRefresh()}>Fetch it again</Button>
      {:else}
        <Button look="link" onclick={() => onRefresh()}>Try again</Button>
        {#if !isInDrawer}<a href="/blocklists/{list.id}">Change the address</a>{/if}
      {/if}
    </div>
  {/if}
</div>

<style>
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
  }
</style>
