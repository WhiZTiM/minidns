<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { isInConflict } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import type { Answer, LocalName, Zone } from '../../api/zones'
  import { getFrame } from '../../frame'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import AnswerText from '../record/AnswerText.svelte'
  import { describeClients, readAnswer } from '../record/draft'

  let { zone, names, canChange }: { zone: Zone; names: LocalName[]; canChange: boolean } = $props()

  const frame = getFrame()

  // Both columns have one line for each answer, and on a phone the answers name their clients themselves.
  const columns: Column<LocalName>[] = [
    { title: 'Name', cell: shortName, width: 30, phone: 'title' },
    { title: 'Clients', cell: clients, width: 27, phone: 'more' },
    { title: 'Answer', cell: answers, phone: 'second' },
  ]

  const known = load(getKnownClients)

  function getClients({ clients }: Answer) {
    return clients && known.data ? describeClients(readAnswer({ clients }, known.data)) : 'Everyone else'
  }
</script>

{#snippet shortName({ name }: LocalName)}
  {#if name === zone.name}<code>{name}</code> <span class="small secondary">the zone itself</span>
  {:else}<code>{name.slice(0, -zone.name.length - 1)}</code>{/if}
{/snippet}
{#snippet clients({ answers }: LocalName)}
  {#if answers.length === 1}<span class="secondary">Everyone</span>
  {:else}
    {#each answers as answer, index}
      <span class="line"><span class="number">{answer.clients && index + 1}</span>{getClients(answer)}</span>
    {/each}
  {/if}
{/snippet}
{#snippet answers({ answers }: LocalName)}
  {#if answers.length === 1}<AnswerText answer={answers[0]} />
  {:else}
    {#each answers as answer, index}
      <span class="line">
        <span class="only-phone">{answer.clients && index + 1} {getClients(answer)}:</span>
        <AnswerText {answer} />
      </span>
    {/each}
  {/if}
{/snippet}

{#snippet below()}<ConflictNote noun="name" />{/snippet}

{#if names.length > 0}
  <Table
    label="Names"
    {columns}
    rows={names}
    getKey={({ name }) => name}
    hasBelow={({ name }) => isInConflict(frame.cluster, 'name', name)}
    {below}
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
    display: block;
  }

  /* An answer that took two lines would stand beside the clients of the next one. */
  @media (width >= 768px) {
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
