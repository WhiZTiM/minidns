<!-- Someone else saved the name first. Shows what is different, and lets a person choose. -->
<script lang="ts">
  import { formatAge, formatNames } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import { describeTtl } from '../local-dns/ttl'
  import AnswerText from './AnswerText.svelte'
  import { describeClients, makeOutcome, type Draft, type DraftAnswer } from './draft'

  interface Props {
    mine: Draft
    theirs: Draft
    changedBy: string
    changedAt: number
    zoneTtl: number
    onChoose: (version: Draft) => void
  }
  let { mine, theirs, changedBy, changedAt, zoneTtl, onChoose }: Props = $props()

  // Text for the time, and an answer that is undefined on the side that does not have it.
  interface Row {
    title: string
    isTime?: boolean
    place: number
  }

  // The last answers belong together, also when there are more on one side.
  const count = $derived(Math.max(mine.answers.length, theirs.answers.length))
  const rows = $derived<Row[]>([
    ...Array.from({ length: count - 1 }, (_, place) => ({ title: `Answer ${place + 1}`, place })),
    { title: 'Everyone else', place: -1 },
    { title: 'Remembered for', isTime: true, place: 0 },
  ])
  const different = $derived(rows.filter((row) => describe(mine, row) !== describe(theirs, row)))
  const same = $derived(rows.filter((row) => !different.includes(row)).map(({ title }) => title))

  const columns: Column<Row>[] = $derived([
    { title: 'Part', text: ({ title }) => title, width: 22, phone: 'title' },
    { title: 'Yours', cell: myCell, width: 39, phone: 'second' },
    { title: `${changedBy}’s`, cell: theirCell, phone: 'third' },
  ])

  function findAnswer({ answers }: Draft, place: number): DraftAnswer | undefined {
    return place < 0 ? answers.at(-1) : answers.slice(0, -1)[place]
  }

  function describe(draft: Draft, { isTime, place }: Row) {
    if (isTime) return draft.ttl
    const answer = findAnswer(draft, place)
    return answer && JSON.stringify([describeClients(answer), makeOutcome(answer, draft.others)])
  }
</script>

{#snippet cell(draft: Draft, { isTime, place }: Row)}
  {const answer = $derived(findAnswer(draft, place))}
  {#if isTime}{describeTtl(Number(draft.ttl) || zoneTtl)}
  {:else if answer}
    {#if place >= 0}{describeClients(answer)}:{/if}
    <AnswerText answer={makeOutcome(answer, draft.others)} />
  {:else}<span class="secondary">No such answer</span>{/if}
{/snippet}
{#snippet myCell(row: Row)}<span class="only-phone">Yours:</span> {@render cell(mine, row)}{/snippet}
{#snippet theirCell(row: Row)}<span class="only-phone">{changedBy}’s:</span> {@render cell(theirs, row)}{/snippet}

<div class="stack">
  <Verdict kind="warn" title="{changedBy} changed this name while you were editing.">
    Nothing was saved. {changedBy} saved {formatAge(changedAt)}. Choose which version to go on with.
  </Verdict>
  <Table
    label="Your version and {changedBy}’s"
    {columns}
    rows={different}
    getKey={({ title }) => title}
    footer={same.length > 0 ? `The same in both: ${formatNames(same)}.` : undefined}
  />
  <div class="wide-buttons">
    <Button onclick={() => onChoose(theirs)}>Use theirs</Button>
    <Button look="primary" onclick={() => onChoose(mine)}>Keep editing mine</Button>
  </div>
</div>
