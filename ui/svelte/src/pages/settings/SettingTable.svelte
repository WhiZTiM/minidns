<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting, SettingGroup } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import { closeSetting, openSetting } from './openSetting'
  import SettingBelow from './SettingBelow.svelte'
  import Source from './Source.svelte'
  import Value from './Value.svelte'
  import { describeNodes, getValue } from './values'

  let { settings, onSaved }: { settings: Setting[]; onSaved: () => Promise<void> } = $props()

  const frame = getFrame()
  const groupNames: SettingGroup[] = ['Blocking', 'Speed and memory', 'Query log', 'Cluster']

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const openKey = $derived(route.query.get('edit') ?? route.query.get('nodes'))
  const groups = $derived(
    groupNames.map((title) => ({ title, rows: settings.filter((setting) => setting.common?.group === title) })),
  )

  const nodeColumn: Column<Setting> = { title: 'On the nodes', cell: onNodes, width: 19, phone: 'more' }
  const columns: Column<Setting>[] = $derived([
    { title: 'Setting', cell: title, width: 28, phone: 'title' },
    { title: 'Value', cell: value, width: 18, phone: 'title-end' },
    { title: 'Comes from', cell: source, width: 18, phone: 'second' },
    { title: 'Otherwise', cell: otherwise, width: isAlone ? undefined : 11, phone: 'more' },
    ...(isAlone ? [] : [nodeColumn]),
    { title: 'Change', kind: 'action', cell: edit, width: 6 },
  ])

  function hasBelow({ key }: Setting) {
    return key === openKey || isInConflict(frame.cluster, 'setting', key)
  }
</script>

{#snippet title({ key, common }: Setting)}
  {#if key === openKey}<strong>{common!.title}</strong>{:else}{common!.title}{/if}
{/snippet}
{#snippet value(setting: Setting)}<Value {setting} value={getValue(setting)} />{/snippet}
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
    {#if !text}<span class="secondary">Same on all nodes</span>
    {:else if route.query.get('nodes') === setting.key}{text}
    {:else}<Button look="link" onclick={() => openSetting('nodes', setting.key)}>{text}</Button>{/if}
  {:else}<span class="only-phone">Always the same</span>{/if}
{/snippet}
{#snippet edit({ key, common }: Setting)}
  {#if key !== openKey}
    <Button look="link" aria-label="Edit {common!.title}" onclick={() => openSetting('edit', key)}>Edit</Button>
  {/if}
{/snippet}
{#snippet below(setting: Setting)}
  <SettingBelow {setting} isOpen={setting.key === openKey} {onSaved} onClose={closeSetting} />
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
  {hasBelow}
  {below}
  {footer}
/>
