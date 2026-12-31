<script lang="ts">
  import type { Health } from '../../api/health'
  import { poll } from '../../api/poll.svelte'
  import { formatNames, formatTime } from '../../format'
  import { getFrame } from '../../frame'
  import { route, setQuery } from '../../routing.svelte'
  import { getSummary } from '../../summary'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import CheckTable from './CheckTable.svelte'

  let { health }: { health: Health } = $props()

  const frame = getFrame()
  const fewChecks = 7

  let areAllShown = $state(false)
  let now = $state(Date.now())

  const nodes = $derived(frame.cluster.nodes)
  const silent = $derived(nodes.filter((node) => node.silentMinutes !== undefined).map(({ name }) => name))
  const answering = $derived(nodes.map(({ name }) => name).filter((name) => !silent.includes(name)))
  // A node that is not in the cluster, or no more, is not a choice.
  const node = $derived(nodes.find(({ name }) => name === route.query.get('node'))?.name ?? 'all')
  const checks = $derived(health.checks.filter((check) => node === 'all' || check.nodes.includes(node)))
  const problems = $derived(checks.filter((check) => check.result !== 'passing'))
  const watched = $derived(
    checks.filter(({ name, result }) => result === 'passing' && health.watch?.checks.includes(name)),
  )
  const passing = $derived(checks.filter((check) => check.result === 'passing' && !watched.includes(check)))
  const shown = $derived(areAllShown ? passing : passing.slice(0, fewChecks - (health.watch ? 2 : 0)))
  const passingOn = $derived.by(() => {
    if (node !== 'all') return `Passing on ${node}`
    if (nodes.length === 1) return 'Passing'
    return silent.length > 0 ? `Passing on ${formatNames(answering)}` : `Passing on all ${nodes.length} nodes`
  })
  const groups = $derived([
    { title: 'Need attention', checks: problems },
    { title: 'Watched because of this change', checks: watched.map((check) => ({ ...check, advice: stillPassing })) },
    { title: health.watch ? `Other checks, ${passingOn.toLowerCase()}` : passingOn, checks: shown },
  ])
  const stillPassing = { text: 'Passing since the change' }
  const summary = $derived(getSummary(frame.cluster, null, now))
  const seconds = $derived(health.watch && Math.max(0, Math.ceil((health.watch.until - now) / 1000)))

  poll(1, () => (now = Date.now()))
</script>

<div class="stack">
  {#if health.watch}
    {const { change, old, link, checks: names } = $derived(health.watch)}
    <Verdict kind="ok" title="Watching DNS after a change. {seconds} seconds left.">
      At {formatTime(change.at)} {change.by} changed {change.what}. If one of the {names.length} checks below starts to
      fail on a node, minidns puts {old} back by itself and says so here.
      <a href={link.href}>{link.text}</a>
    </Verdict>
  {:else}
    <Verdict kind={summary.mark} title={summary.verdict}>{summary.sentence}</Verdict>
  {/if}
  <div class="related">
    {#if nodes.length > 1}
      <div class="row">
        <Select
          label="Node"
          isCompact
          bind:value={() => node, (chosen) => setQuery({ node: chosen === 'all' ? undefined : chosen })}
          options={[{ value: 'all', text: 'All nodes' }, ...nodes.map(({ name }) => ({ value: name, text: name }))]}
        />
        {#if silent.length > 0 && (node === 'all' || silent.includes(node))}
          <span class="small"><Status kind="warn">No current results from {formatNames(silent)}.</Status></span>
        {/if}
      </div>
    {/if}
    {#if checks.length > 0}
      <CheckTable
        {groups}
        footer={shown.length < passing.length
          ? `${shown.length + watched.length} of the ${passing.length + watched.length} checks that pass`
          : undefined}
        loadMore={shown.length < passing.length
          ? { text: `Show all ${passing.length + watched.length}`, onChoose: () => (areAllShown = true) }
          : undefined}
      />
    {/if}
  </div>
</div>
