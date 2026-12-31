<script lang="ts">
  import { MediaQuery } from 'svelte/reactivity'
  import { ApiError } from '../../api/api'
  import { applyAgain, leaveSafeMode, type Check, type RevertedChange, type SafeMode } from '../../api/health'
  import { formatTime } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import CheckTable from './CheckTable.svelte'

  interface Props {
    safeMode: SafeMode
    checks: Check[]
    isRoot: boolean
    onChanged: () => Promise<void>
  }
  let { safeMode, checks, isRoot, onChanged }: Props = $props()

  let isLeaving = $state(false)

  const count = $derived(safeMode.changes.length)
  const changes = $derived(count === 1 ? '1 change' : `${count} changes`)
  const failing = $derived(checks.filter((check) => check.result !== 'passing'))

  // The buttons stand under the row where they have no room at its end.
  const isNarrow = new MediaQuery('(width < 1000px)')
  const columns = $derived<Column<RevertedChange>[]>([
    { title: 'Change', cell: change, width: 34, phone: 'title' },
    { title: 'By', kind: 'name', text: ({ by }) => by, width: isNarrow.current ? 12 : 7, phone: 'more' },
    { title: 'At', text: ({ at }) => formatTime(at), width: isNarrow.current ? 12 : 7, phone: 'title-end' },
    { title: 'Its part in the failure', cell: part, width: isNarrow.current ? undefined : 22, phone: 'second' },
    ...(isRoot && !isNarrow.current ? [{ title: 'Actions', kind: 'action' as const, cell: actions }] : []),
  ])

  async function leave() {
    isLeaving = true
    await run(leaveSafeMode, 'Safe mode is over. Everyone can make changes again.')
    isLeaving = false
  }

  async function run(write: () => Promise<void>, text: string) {
    try {
      await write()
      await onChanged()
      showToast({ text })
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

{#snippet value(text: string, isValue?: boolean)}{#if isValue}<code>{text}</code>{:else}{text}{/if}{/snippet}
{#snippet change({ text, from, to, isValue }: RevertedChange)}
  {text}
  <span class="line small secondary">{@render value(from, isValue)} changed to {@render value(to, isValue)}</span>
{/snippet}
{#snippet part({ part, isAppliedAgain }: RevertedChange)}
  {#if isAppliedAgain}<Status kind="ok">Applied again</Status>
  {:else if part === 'recent'}
    Not the cause
    <span class="line small secondary">Reverted because it was made in the same minute.</span>
  {:else if safeMode.isFailing}
    Blamed at first
    <span class="line small secondary">DNS still fails without it.</span>
  {:else}<Status kind="bad"><strong>The cause</strong></Status>{/if}
{/snippet}
{#snippet actions({ id, text, part, editHref, isAppliedAgain }: RevertedChange)}
  {#if !isAppliedAgain}
    <div class="actions">
      {#if part === 'recent'}
        <Button
          aria-label="Apply again: {text}"
          onclick={() => run(() => applyAgain(id), `Applied again: ${text}. Watching DNS for 60 seconds.`)}
        >
          Apply again
        </Button>
      {/if}
      <Button href={editHref} aria-label="Edit and try again: {text}">Edit and try again</Button>
    </div>
  {/if}
{/snippet}
{#snippet title()}
  DNS stopped working on <span class="node">{safeMode.node}</span>, so {changes}
  {count === 1 ? 'was' : 'were'} reverted.
{/snippet}
{#snippet leaveButton()}
  <div class="leave">
    <Button look={safeMode.isFailing ? 'plain' : 'primary'} disabled={isLeaving} onclick={leave}>
      Leave safe mode
    </Button>
    <span class="small secondary">
      Keeps the settings as they are now, and lets everyone make changes again.
      {#if safeMode.isFailing}It does not repair DNS.{/if}
    </span>
  </div>
{/snippet}

{#if safeMode.isFailing}
  <Verdict kind="bad" title="Safe mode: DNS is still failing." actions={isRoot ? leaveButton : undefined}>
    Reverting {changes} did not help, so {count === 1 ? 'it was' : 'they were'} probably not the cause. {safeMode.node}
    answers only the names it still remembers.
  </Verdict>
  <CheckTable groups={[{ title: 'Failing now', checks: failing }]} />
{:else}
  <Verdict
    kind="bad"
    {title}
    actions={isRoot ? leaveButton : undefined}
  >
    At {formatTime(safeMode.at)} {safeMode.reason}. minidns put back the settings from before, on every node, and DNS is
    working again. <code class="caption">{safeMode.check}</code>
  </Verdict>
{/if}
<Section title={count === 1 ? 'The change that was reverted' : `The ${count} changes that were reverted`}>
  <Table
    label="Reverted changes"
    {columns}
    rows={safeMode.changes}
    getKey={({ id }) => id}
    hasBelow={(change) => isRoot && isNarrow.current && !change.isAppliedAgain}
    below={actions}
  />
</Section>

<style>
  .line {
    display: block;
  }

  .leave,
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }

  .actions {
    padding-top: 4px;
  }

  @media (width >= 1000px) {
    .actions {
      justify-content: flex-end;
      padding-block: 8px;
    }
  }

  /* Its name does not go over two lines. */
  .node {
    white-space: nowrap;
  }
</style>
