<!-- What is wrong and what to do about it, and what works, in words that need no knowledge of DNS. -->
<script lang="ts">
  import type { Health } from '../../api/health'
  import { poll } from '../../api/poll.svelte'
  import { formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { getSummary } from '../../summary'
  import Disclosure from '../../ui/Disclosure.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import AllChecks from './AllChecks.svelte'
  import ProblemTable from './ProblemTable.svelte'

  interface Ability {
    text: string
    meaning: string
    // All of them have to pass.
    checks: string[]
  }

  let { health }: { health: Health } = $props()

  const frame = getFrame()

  const abilities: Ability[] = [
    {
      text: 'Devices get answers',
      meaning: 'For your own names and for the internet.',
      checks: ['dns.self_query', 'dns.listening', 'dns.upstream.any'],
    },
    {
      text: 'The blocklists are in use',
      meaning: 'They are loaded, and can be read again after a restart.',
      checks: ['blocklist.loaded', 'blocklist.read'],
    },
    {
      text: 'Your settings are safe',
      meaning: 'They are stored without errors.',
      checks: ['store.integrity', 'dns.snapshot.valid'],
    },
    {
      text: 'There is enough room',
      meaning: 'Disk space and memory are far from their limits.',
      checks: ['store.disk_space', 'sys.memory'],
    },
    {
      text: 'Another node can take over',
      meaning: `If ${frame.cluster.primary ?? 'the primary'} fails, changes can still be made.`,
      checks: ['cluster.primary_known', 'cluster.eligible'],
    },
  ]
  const columns: Column<Ability>[] = [
    { title: 'Works', cell: ability, width: 33.5, phone: 'title' },
    { title: 'What that means', text: ({ meaning }) => meaning, phone: 'second' },
  ]

  let now = $state(Date.now())

  const problems = $derived(health.checks.filter(({ result }) => result !== 'passing'))
  const passing = $derived(health.checks.filter(({ result }) => result === 'passing').map(({ name }) => name))
  const working = $derived(abilities.filter(({ checks }) => checks.every((name) => passing.includes(name))))
  const summary = $derived(getSummary(frame.cluster))
  const seconds = $derived(health.watch && Math.max(0, Math.ceil((health.watch.until - now) / 1000)))

  poll(1, () => (now = Date.now()))
</script>

{#snippet ability({ text }: Ability)}<Status kind="ok">{text}</Status>{/snippet}

{#if health.watch}
  {const { change, old, link } = $derived(health.watch)}
  <Verdict kind="ok" title="Watching DNS after a change. {seconds} seconds left.">
    At {formatTime(change.at)} {change.by} changed {change.what}. If DNS stops working on a node, minidns puts {old} back by
    itself and says so here.
    <a href={link.href}>{link.text}</a>
  </Verdict>
{:else}
  <Verdict kind={summary.mark} title={summary.verdict}>{summary.sentence}</Verdict>
{/if}
<div class="stack">
  {#if problems.length > 0}<ProblemTable {problems} />{/if}
  {#if working.length > 0}<Table label="Works" rows={working} {columns} getKey={({ text }) => text} />{/if}
  <Disclosure title="All checks" summary="{passing.length} of {health.checks.length} pass">
    <AllChecks {health} />
  </Disclosure>
</div>
