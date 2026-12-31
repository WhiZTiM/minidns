<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { isInConflict } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import type { Answer, LocalName, Zone } from '../../api/zones'
  import { getFrame } from '../../frame'
  import AndMore from '../../ui/AndMore.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import AnswerLineText from '../record/AnswerLineText.svelte'
  import { getAnswerLines, type AnswerLine } from '../record/answerLines'
  import { describeClients, readAnswer } from '../record/draft'

  let { zone, names, canChange }: { zone: Zone; names: LocalName[]; canChange: boolean } = $props()

  const frame = getFrame()

  // The row has the answer for everyone, and the exceptions open under it. On a phone each answer names its clients.
  const columns: Column<LocalName>[] = [
    { title: 'Name', cell: shortName, width: 23, phone: 'title' },
    { title: 'Clients', cell: clients, width: 26, phone: 'more', opened: otherClients },
    { title: 'Answer', cell: mainAnswer, phone: 'second', opened: otherAnswers },
  ]

  const known = load(getKnownClients)

  function isLocked({ name }: LocalName) {
    return isInConflict(frame.cluster, 'name', name)
  }

  // Both columns show these, so that a line of one stands beside that of the other. The clients are left out where
  // they are those of the line above.
  function getOtherLines(localName: LocalName): { number?: number; clients?: string; line: AnswerLine }[] {
    const { answers } = localName
    const mainLines = getAnswerLines(answers.at(-1)!).map((line, index) => ({
      clients: index === 0 ? (answers.length > 1 ? 'Everyone else' : 'Everyone') : undefined,
      line,
    }))
    const exceptions = answers.slice(0, -1).flatMap((answer, place) =>
      getAnswerLines(answer).map((line, index) => ({
        ...(index === 0 && { number: place + 1, clients: getClients(answer) }),
        line,
      })),
    )
    // The first line is in the row already, unless the row says that there are two versions.
    return isLocked(localName) ? [...exceptions, ...mainLines] : [...mainLines.slice(1), ...exceptions]
  }

  function getClients({ clients }: Answer) {
    return known.data && describeClients(readAnswer({ clients }, known.data))
  }
</script>

{#snippet shortName({ name }: LocalName)}
  {#if name === zone.name}The zone itself{:else}<code>{name.slice(0, -zone.name.length - 1)}</code>{/if}
{/snippet}
{#snippet clients({ answers }: LocalName)}
  {const exceptions = $derived(answers.length - 1)}
  {#if exceptions === 0}<span class="secondary">Everyone</span>
  {:else}Everyone, {exceptions} {exceptions === 1 ? 'exception' : 'exceptions'}{/if}
{/snippet}
{#snippet mainAnswer(localName: LocalName)}
  {#if isLocked(localName)}<Status kind="warn" isMarkLast><strong>Two versions</strong></Status>
  {:else}
    <AndMore count={getOtherLines(localName).length}>
      <AnswerLineText line={getAnswerLines(localName.answers.at(-1)!)[0]} />
    </AndMore>
  {/if}
{/snippet}
{#snippet otherClients(localName: LocalName)}
  {#each getOtherLines(localName) as { number, clients }, index (index)}
    <div class="line"><span class="number">{number}</span>{clients}&nbsp;</div>
  {/each}
{/snippet}
{#snippet otherAnswers(localName: LocalName)}
  {#each getOtherLines(localName) as { number, clients, line }, index (index)}
    <div class="line">
      {#if clients}<span class="only-phone">{number} {clients}:</span>{/if}
      <AnswerLineText {line} />
    </div>
  {/each}
  {#if isLocked(localName)}<ConflictNote noun="name" />{/if}
{/snippet}

{#if names.length > 0}
  <Table
    label="Names"
    {columns}
    rows={names}
    getKey={({ name }) => name}
    canOpen={(localName) => isLocked(localName) || getOtherLines(localName).length > 0}
    detailHref={({ name }) => `/local-dns/${encodeURIComponent(zone.name)}/names/${encodeURIComponent(name)}`}
  />
{:else}
  <EmptyState
    title="This zone has no names yet."
    action={canChange ? { text: 'Add name', href: `/local-dns/${encodeURIComponent(zone.name)}/add-name` } : undefined}
  />
{/if}

<style>
  .line {
    margin-bottom: 4px;
  }

  /* An answer that took two lines would stand beside the clients of the next one. The drawer shows all of it. */
  @media (width >= 1000px) {
    .line {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .number {
    display: inline-block;
    width: 20px;
    color: var(--text-secondary);
  }
</style>
