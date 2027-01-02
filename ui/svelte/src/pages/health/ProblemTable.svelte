<script lang="ts">
  import type { Check } from '../../api/health'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  let { problems }: { problems: Check[] } = $props()

  const columns: Column<Check>[] = [
    { title: 'Needs attention', cell: problem, width: 33.5, phone: 'title' },
    { title: 'What to do', text: ({ advice }) => advice?.text ?? '', width: 47.5, phone: 'second' },
    { title: 'Open', cell: link, kind: 'action' },
  ]
</script>

{#snippet problem({ text, result }: Check)}
  <Status kind={result === 'passing' ? 'ok' : result}><strong>{text}</strong></Status>
{/snippet}
{#snippet link({ advice }: Check)}
  {#if advice?.link}<a href={advice.link.href}>{advice.link.text}</a>{/if}
{/snippet}

<Table label="Needs attention" rows={problems} {columns} getKey={({ name }) => name} />
