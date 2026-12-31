<script lang="ts">
  import type { ExplainedLocalName } from '../../dns/queries'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type Answer = ExplainedLocalName['answers'][number]

  let { answers }: { answers: Answer[] } = $props()

  const columns: Column<Answer>[] = [
    { title: 'Clients', text: (answer) => answer.clients, width: 44, phone: 'title' },
    { title: 'Answer', cell: values, phone: 'second' },
  ]
</script>

{#snippet values(answer: Answer)}
  {#each answer.values as value (value)}<code>{value}</code>{:else}Does not exist{/each}
{/snippet}

<Section title="What other clients get">
  <Table label="What other clients get" {columns} rows={answers} getKey={(answer) => answer.clients} />
</Section>

<style>
  code {
    display: block;
    line-height: inherit;
  }
</style>
