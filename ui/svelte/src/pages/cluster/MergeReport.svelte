<!-- What happened to the changes of both sides without anyone choosing. -->
<script lang="ts">
  import type { Merge, MergedItem } from '../../api/conflicts'
  import { formatAge, formatNames } from '../../format'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'

  let { merge }: { merge: Merge } = $props()

  const fewItems = 3

  let areAllShown = $state(false)

  const shown = $derived(areAllShown ? merge.merged : merge.merged.slice(0, fewItems))
  const hasMore = $derived(shown.length < merge.merged.length)

  const columns: Column<MergedItem>[] = [
    { title: 'Item', cell: item, width: 41, phone: 'title' },
    { title: 'What happened', text: ({ whatHappened }) => whatHappened, width: 45, phone: 'second', opened: setAside },
    { title: 'Written by', cell: writers, phone: 'title-end' },
  ]
</script>

{#snippet item({ item, name }: MergedItem)}{item} {#if name}<code>{name}</code>{/if}{/snippet}
{#snippet setAside({ setAside }: MergedItem)}<p class="small secondary">Set aside: {setAside}.</p>{/snippet}
{#snippet writers({ writtenBy }: MergedItem)}<code>{writtenBy.join(', ')}</code>{/snippet}

{#if merge.items.length === 0}
  <Verdict kind="ok" title="Nothing is left to choose.">
    {formatNames(merge.nodes)} lost contact {formatAge(merge.at)}, and each took changes. All of them are settled.
  </Verdict>
{/if}
<Section title="Merged automatically">
  <Table
    label="Merged automatically"
    {columns}
    rows={shown}
    getKey={({ id }) => id}
    canOpen={({ setAside }) => setAside !== undefined}
    footer={hasMore ? `${shown.length} of ${merge.merged.length} items` : undefined}
    loadMore={hasMore
      ? { text: `Show all ${merge.merged.length}`, onChoose: () => (areAllShown = true) }
      : undefined}
  />
</Section>
