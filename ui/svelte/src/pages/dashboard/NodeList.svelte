<script lang="ts">
  import { formatCount, formatMinutes } from '../../format'
  import { getDashboard, getNodes, minutesSinceAnswer, type MockState, type Range } from '../../mockRedesign'
  import { pages } from '../../pageLinks'
  import { isPhone } from '../../ui/isPhone'
  import Mark from '../../ui/Mark.svelte'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type Node = ReturnType<typeof getNodes>[number]

  let { state, range }: { state: MockState; range: Range } = $props()

  // The mock has the counts of each node for 24 hours only.
  const factor = $derived(getDashboard('all', range).queries / getDashboard('all', '24h').queries)
  const columns = $derived<Column<Node>[]>([
    { title: 'Node', width: 24, phone: 'title', cell: name },
    { title: 'Role', width: 18, phone: 'second-end', cell: role },
    { title: 'State', width: 38, phone: 'second', cell: answers },
    { title: `Queries, ${range === '24h' ? '24 h' : '7 d'}`, kind: 'number', phone: 'title-end', cell: queries },
  ])
</script>

{#snippet name(node: Node)}
  <span class="node">
    <Mark kind={node.queries === null ? 'bad' : 'ok'} />
    <a class="quiet" href={pages.cluster}><code>{node.name}</code></a>
  </span>
{/snippet}
{#snippet role(node: Node)}<span class="secondary">{node.role}</span>{/snippet}
{#snippet answers(node: Node)}
  <span class="state">
    {#if node.queries === null}<strong>No answer for {formatMinutes(minutesSinceAnswer['nas-1'])}</strong>
    {:else}Answering{/if}
  </span>
{/snippet}
{#snippet queries(node: Node)}
  {#if node.queries === null}<span class="secondary">Not counted</span>
  {:else}<a class="quiet" href={pages.queryLog}>{formatCount(Math.round(node.queries * factor))}</a>{/if}
{/snippet}
{#snippet table()}<Table label="Nodes" {columns} rows={getNodes(state)} getKey={(node) => node.name} />{/snippet}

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
