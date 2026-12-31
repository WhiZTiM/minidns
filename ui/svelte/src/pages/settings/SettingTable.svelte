<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting, SettingGroup } from '../../api/settings'
  import { getFrame } from '../../frame'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import { getSettingHref } from './openSetting'
  import Source from './Source.svelte'
  import Value from './Value.svelte'
  import { describeNodes, getValue } from './values'

  let { settings }: { settings: Setting[] } = $props()

  const frame = getFrame()
  const groupNames: SettingGroup[] = ['Blocking', 'Speed and memory', 'Query log', 'Cluster']

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const groups = $derived(
    groupNames.map((title) => ({ title, rows: settings.filter((setting) => setting.common?.group === title) })),
  )

  const nodeColumn: Column<Setting> = { title: 'On the nodes', cell: onNodes, phone: 'more' }
  const columns: Column<Setting>[] = $derived([
    { title: 'Setting', cell: title, width: 32.3, phone: 'title' },
    { title: 'Value', cell: value, width: 21.2, phone: 'title-end', opened: versionInUse },
    { title: 'Comes from', cell: source, width: 18, phone: 'second' },
    { title: 'Otherwise', cell: otherwise, width: isAlone ? undefined : 11.5, phone: 'more' },
    ...(isAlone ? [] : [nodeColumn]),
  ])

  function isLocked({ key }: Setting) {
    return isInConflict(frame.cluster, 'setting', key)
  }
</script>

{#snippet title({ common }: Setting)}
  {common!.title}
{/snippet}
{#snippet value(setting: Setting)}
  {#if isLocked(setting)}<Status kind="warn" isMarkLast><strong>Two versions</strong></Status>
  {:else}<Value {setting} value={getValue(setting)} />{/if}
{/snippet}
{#snippet versionInUse(setting: Setting)}
  <div class="lines small">
    <p>In use now: <Value {setting} value={getValue(setting)} /></p>
    <ConflictNote noun="setting" />
  </div>
{/snippet}
{#snippet source(setting: Setting)}
  <Source {setting} {isAlone} />
{/snippet}
{#snippet otherwise(setting: Setting)}
  {#if setting.value !== undefined}<Value {setting} value={setting.builtIn} />
  {:else}<span class="only-phone">The same</span>{/if}
{/snippet}
{#snippet onNodes(setting: Setting)}
  {#if setting.nodeValues}
    {const text = $derived(describeNodes(setting))}
    {#if text}{text}{:else}<span class="secondary">All the same</span>{/if}
  {:else}<span class="only-phone">Always the same</span>{/if}
{/snippet}
{#snippet footer()}
  <p>
    Resolvers are under <a href="/upstreams">Upstreams</a>, nodes under <a href="/cluster">Cluster</a>, and what minidns
    checks about itself under <a href="/cluster/health">Health</a>.
  </p>
{/snippet}

<Table
  label="Settings"
  {columns}
  {groups}
  groupLink={({ title }) => (title === 'Cluster' ? { text: 'Open cluster', href: '/cluster' } : undefined)}
  getKey={({ key }) => key}
  detailHref={({ key }) => getSettingHref(key)}
  canOpen={isLocked}
  {footer}
/>
