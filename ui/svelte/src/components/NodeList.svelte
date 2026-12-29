<script lang="ts">
  import { formatCount, formatMinutes } from '../format'
  import { isPhone } from '../layout'
  import { getDashboard, getNodes, minutesSinceAnswer, type MockState, type Range } from '../mockRedesign'
  import Mark from './Mark.svelte'
  import PageLink from './PageLink.svelte'

  let { state, range }: { state: MockState; range: Range } = $props()

  // The mock has the counts of each node for 24 hours only.
  const factor = $derived(getDashboard('all', range).queries / getDashboard('all', '24h').queries)
  const nodes = $derived(
    getNodes(state).map(({ name, role, queries }) => ({
      name,
      role,
      queries: queries === null ? null : formatCount(Math.round(queries * factor)),
    })),
  )
  const noAnswer = `No answer for ${formatMinutes(minutesSinceAnswer['nas-1'])}`
</script>

{#snippet count(queries: string | null)}
  {#if queries === null}
    <span class="secondary">Not counted</span>
  {:else}
    <PageLink class="quiet-link number">{queries}</PageLink>
  {/if}
{/snippet}

{#if isPhone.current}
  <section>
    <h2 class="small-heading">Nodes</h2>
    <ul>
      {#each nodes as node (node.name)}
        <li>
          <div class="line">
            <span class="node">
              <Mark kind={node.queries === null ? 'bad' : 'ok'} />
              <PageLink class="quiet-link name">{node.name}</PageLink>
              <span class="small secondary">{node.role}</span>
            </span>
            {@render count(node.queries)}
          </div>
          <div class={['small', 'state', node.queries === null ? 'missing' : 'secondary']}>
            {node.queries === null ? noAnswer : 'Answering'}
          </div>
        </li>
      {/each}
    </ul>
  </section>
{:else}
  <table class="table" aria-label="Nodes">
    <thead>
      <tr>
        <th scope="col" class="name-column">Node</th>
        <th scope="col" class="role-column">Role</th>
        <th scope="col" class="state-column">State</th>
        <th scope="col" class="count-column">Queries, {range === '24h' ? '24 h' : '7 d'}</th>
      </tr>
    </thead>
    <tbody>
      {#each nodes as node (node.name)}
        <tr>
          <th scope="row">
            <span class="node">
              <Mark kind={node.queries === null ? 'bad' : 'ok'} />
              <PageLink class="quiet-link name">{node.name}</PageLink>
            </span>
          </th>
          <td class="secondary">{node.role}</td>
          <td class={{ missing: node.queries === null }}>{node.queries === null ? noAnswer : 'Answering'}</td>
          <td class="number">{@render count(node.queries)}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  .name-column {
    width: 24%;
  }

  .role-column {
    width: 18%;
  }

  .state-column {
    width: 38%;
  }

  .count-column {
    text-align: right;
  }

  .node {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  td.missing,
  .missing {
    font-weight: 600;
  }

  h2 {
    margin-bottom: 4px;
  }

  li {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }

  li :global(.name) {
    font-size: 14px;
  }

  .line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .state {
    padding-left: 18px;
  }
</style>
