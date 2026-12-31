<script lang="ts">
  import type { ExplainedLocalName } from '../../dns/queries'
  import AndMore from '../../ui/AndMore.svelte'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type Answer = ExplainedLocalName['answers'][number]

  let { answers }: { answers: Answer[] } = $props()

  const columns: Column<Answer>[] = [
    { title: 'Clients', text: (answer) => answer.clients, width: 40, phone: 'title' },
    { title: 'Answer', cell: firstValue, phone: 'second', opened: otherValues },
  ]
</script>

{#snippet firstValue({ values }: Answer)}
  {#if values.length > 0}<AndMore count={values.length - 1}><code>{values[0]}</code></AndMore>
  {:else}Does not exist{/if}
{/snippet}
{#snippet otherValues({ values }: Answer)}
  {#each values.slice(1) as value (value)}<div><code>{value}</code></div>{/each}
{/snippet}

<Section title="What other clients get">
  <Table
    label="What other clients get"
    {columns}
    rows={answers}
    getKey={(answer) => answer.clients}
    canOpen={({ values }) => values.length > 1}
  />
</Section>
