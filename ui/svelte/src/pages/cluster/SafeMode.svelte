<script lang="ts">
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

  const columns = $derived<Column<RevertedChange>[]>([
    { title: 'Change', text: ({ text }) => text, width: 32.4, phone: 'title' },
    { title: 'From and to', cell: values, width: 40.2, phone: 'second', opened: more },
    { title: 'Its part', cell: part, width: isRoot ? 15.8 : undefined, phone: 'third' },
    ...(isRoot ? [{ title: 'Actions', kind: 'action' as const, cell: nextStep }] : []),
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
{#snippet values({ from, to, isValue }: RevertedChange)}
  {@render value(from, isValue)} to {@render value(to, isValue)}
{/snippet}
{#snippet part({ part, isAppliedAgain }: RevertedChange)}
  {#if isAppliedAgain}<Status kind="ok" isMarkLast>Applied again</Status>
  {:else if part === 'recent'}Not the cause
  {:else if safeMode.isFailing}Blamed at first
  {:else}<Status kind="bad" isMarkLast><strong>The cause</strong></Status>{/if}
{/snippet}
{#snippet more({ text, by, at, part, editHref, isAppliedAgain }: RevertedChange)}
  <div class="lines small">
    <p class="secondary">
      Changed by {by} at {formatTime(at)}.
      {#if part === 'recent'}Reverted because it was made in the same minute.
      {:else if safeMode.isFailing}DNS still fails without it.{/if}
    </p>
    {#if isRoot && part === 'recent' && !isAppliedAgain}
      <div><a href={editHref} aria-label="Edit and try again: {text}">Edit and try again</a></div>
    {/if}
  </div>
{/snippet}
<!-- For a change that did no harm, that is to make it again. The other choice is in the opened row. -->
{#snippet nextStep({ id, text, part, editHref, isAppliedAgain }: RevertedChange)}
  {#if part !== 'recent'}<a href={editHref} aria-label="Edit and try again: {text}">Edit</a>
  {:else if !isAppliedAgain}
    <Button
      look="link"
      aria-label="Apply again: {text}"
      onclick={() => run(() => applyAgain(id), `Applied again: ${text}. Watching DNS for 60 seconds.`)}
    >
      Apply again
    </Button>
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
    canOpen={() => true}
  />
</Section>

<style>
  .leave {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }

  /* Its name does not go over two lines. */
  .node {
    white-space: nowrap;
  }
</style>
