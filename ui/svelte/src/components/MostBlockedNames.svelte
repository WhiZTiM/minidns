<script lang="ts">
  import { formatCount } from '../format'
  import { isPhone } from '../layout'
  import type { Dashboard } from '../mockRedesign'
  import PageLink from './PageLink.svelte'

  let { names, onExplain }: { names: Dashboard['topBlocked']; onExplain: (name: string) => void } = $props()
</script>

{#snippet why(name: string)}
  <button class="link" type="button" aria-label="Why? {name}" onclick={() => onExplain(name)}>Why?</button>
{/snippet}

<section>
  <div class="title-row">
    <h2>Most blocked names</h2>
    <PageLink class="link">All blocked queries</PageLink>
  </div>
  {#if isPhone.current}
    <ul class="rows">
      {#each names as blocked (blocked.name)}
        <li>
          <div class="row-line">
            <span class="name">{blocked.name}</span>
            <PageLink class="quiet-link number">{formatCount(blocked.queries)}</PageLink>
          </div>
          <div class="reason secondary">
            <span>List: {blocked.list}</span>
            {@render why(blocked.name)}
          </div>
        </li>
      {/each}
    </ul>
  {:else}
    <table class="table" aria-label="Most blocked names">
      <thead>
        <tr>
          <th scope="col" class="name-column">Name</th>
          <th scope="col" class="list-column">Blocked by list</th>
          <th scope="col" class="count-column number">Queries</th>
          <td></td>
        </tr>
      </thead>
      <tbody>
        {#each names as blocked (blocked.name)}
          <tr>
            <th scope="row"><span class="name">{blocked.name}</span></th>
            <td class="secondary">{blocked.list}</td>
            <td class="number"><PageLink class="quiet-link number">{formatCount(blocked.queries)}</PageLink></td>
            <td class="number">{@render why(blocked.name)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</section>

<style>
  .name-column {
    width: 46%;
  }

  .list-column {
    width: 24%;
  }

  .count-column {
    width: 16%;
  }

  thead td {
    border-bottom: 1px solid var(--line2);
  }

  li {
    padding: 6px 0;
  }

  .reason {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    height: 32px;
    font-size: var(--small-size);
  }
</style>
