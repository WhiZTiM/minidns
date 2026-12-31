<script lang="ts">
  import type { ClusterNode } from '../../api/cluster'
  import type { Range, Stats } from '../../api/stats'
  import { formatCount, formatMinutes } from '../../format'
  import { isPhone } from '../../ui/isPhone'
  import Mark from '../../ui/Mark.svelte'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  interface Props {
    nodes: ClusterNode[]
    // Undefined while they load.
    queries: Stats['queriesByNode'] | undefined
    range: Range
  }
  let { nodes, queries, range }: Props = $props()

  const columns = $derived<Column<ClusterNode>[]>([
    { title: 'Node', width: 24, phone: 'title', cell: name },
    { title: 'Role', width: 18, phone: 'second-end', cell: role },
    { title: 'State', width: 38, phone: 'second', cell: answers },
    { title: `Queries, ${range === '24h' ? '24 h' : '7 d'}`, kind: 'number', phone: 'title-end', cell: count },
  ])
</script>

{#snippet name(node: ClusterNode)}
  <span class="node">
    <Mark kind={node.silentMinutes === undefined ? 'ok' : 'bad'} />
    <a class="quiet" href="/cluster"><code>{node.name}</code></a>
  </span>
{/snippet}
{#snippet role(node: ClusterNode)}<span class="secondary">{node.role}</span>{/snippet}
{#snippet answers(node: ClusterNode)}
  <span class="state">
    {#if node.silentMinutes === undefined}Answering
    {:else}<strong>No answer for {formatMinutes(node.silentMinutes)}</strong>{/if}
  </span>
{/snippet}
{#snippet count(node: ClusterNode)}
  {#if node.silentMinutes !== undefined}<span class="secondary">Not counted</span>
  {:else if queries}<a class="quiet" href="/query-log?node={node.name}">{formatCount(queries[node.name])}</a>{/if}
{/snippet}
{#snippet table()}<Table label="Nodes" {columns} rows={nodes} getKey={(node) => node.name} />{/snippet}

{#if isPhone.current}
  <Section title="Nodes" isQuiet>{@render table()}</Section>
{:else}
  {@render table()}
{/if}

<style>
  .node {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  /* On a phone it stands under the name. */
  @media (width < 768px) {
    .state {
      display: block;
      padding-left: 18px;
    }

    strong {
      color: var(--text);
    }
  }
</style>
