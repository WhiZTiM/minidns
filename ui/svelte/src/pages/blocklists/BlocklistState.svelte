<!-- How a list is doing, and what can be done about it. The table and the drawer use it. -->
<script lang="ts">
  import type { Blocklist } from '../../api/blocklists'
  import { formatAge } from '../../format'
  import Button from '../../ui/Button.svelte'
  import { isInModal } from '../../ui/modalContext'
  import Status from '../../ui/Status.svelte'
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

{#if !list.isOn}
  <Status detail="Its names are not blocked."><span class="off">Off</span></Status>
{:else if list.fetching}
  <Status detail={list.updatedAt ? 'The old version is in use until then.' : 'Nothing is blocked by it yet.'}>
    Being {list.updatedAt ? 'updated' : 'fetched'}
  </Status>
{:else if list.problem}
  <div class="lines">
    <Status kind="warn" detail={describeProblem(list)}>
      <strong>
        {#if list.problem.kind === 'shrunk'}New version not used
        {:else if list.updatedAt}Last updated {formatAge(list.updatedAt)}
        {:else}Could not be fetched{/if}
      </strong>
    </Status>
    {#if onRefresh}
      <div class="under-words small">
        {#if list.problem.kind === 'shrunk'}
          <Button look="link" onclick={() => onRefresh(true)}>Use the new version anyway</Button>
          <Button look="link" onclick={() => onRefresh()}>Fetch it again</Button>
        {:else}
          <Button look="link" onclick={() => onRefresh()}>Try again</Button>
          {#if !isInDrawer}<a href="/blocklists/{list.id}">Change the address</a>{/if}
        {/if}
      </div>
    {/if}
  </div>
{:else}
  <Status kind="ok">Updated {formatAge(list.updatedAt!)}</Status>
{/if}

<style>
  /* Under the words of the state, not under its mark. */
  .under-words {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
    padding-left: 18px;
  }

  /* Also dark on a phone, where the state of a list is grey. */
  .off {
    color: var(--text);
  }

  @media (width < 768px) {
    .under-words {
      margin-bottom: 6px;
    }
  }
</style>
