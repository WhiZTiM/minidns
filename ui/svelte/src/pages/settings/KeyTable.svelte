<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route, setQuery } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { closeSetting, openSetting } from './openSetting'
  import SettingBelow from './SettingBelow.svelte'
  import Source from './Source.svelte'
  import { getValue } from './values'

  let { settings, onSaved }: { settings: Setting[]; onSaved: () => Promise<void> } = $props()

  const frame = getFrame()

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const searched = $derived(route.query.get('search') ?? '')
  const openKey = $derived(route.query.get('edit') ?? route.query.get('nodes'))
  const found = $derived(settings.filter(({ key }) => key.includes(searched.trim().toLowerCase())))

  const nodeColumn: Column<Setting> = { title: 'Different on a node', cell: onNodes, width: 22, phone: 'more' }
  const columns: Column<Setting>[] = $derived([
    { title: 'Key', kind: 'name', text: ({ key }) => key, width: 32, phone: 'title' },
    { title: 'Value', kind: 'name', text: getValue, width: 16, phone: 'title-end' },
    { title: 'Comes from', cell: source, width: isAlone ? undefined : 24, phone: 'second' },
    ...(isAlone ? [] : [nodeColumn]),
    { title: 'Change', kind: 'action', cell: edit, width: isAlone ? 10 : undefined },
  ])

  function hasBelow({ key, isReadOnly }: Setting) {
    return (key === openKey && !isReadOnly) || isInConflict(frame.cluster, 'setting', key)
  }
</script>

{#snippet source(setting: Setting)}
  <Source {setting} {isAlone} />
{/snippet}
{#snippet onNodes({ key, nodeValues = {} }: Setting)}
  {#each Object.entries(nodeValues) as [node, value] (node)}
    <Button look="link" aria-label="{key} on {node}" onclick={() => openSetting('nodes', key)}>
      {node}: {value}
    </Button>
  {:else}<span class="only-phone">None</span>
  {/each}
{/snippet}
{#snippet edit({ key, isReadOnly }: Setting)}
  {#if !isReadOnly && key !== openKey}
    <Button look="link" aria-label="Edit {key}" onclick={() => openSetting('edit', key)}>Edit</Button>
  {/if}
{/snippet}
{#snippet below(setting: Setting)}
  <SettingBelow {setting} isOpen={setting.key === openKey} {onSaved} onClose={closeSetting} />
{/snippet}

<div class="related">
  <div class="search">
    <TextField
      label="Search keys"
      type="search"
      isLabelHidden
      placeholder="Search keys"
      bind:value={() => searched, (typed) => setQuery({ search: typed || undefined })}
    />
  </div>
  {#if found.length === 0}
    <EmptyState
      kind="filtered"
      title="No key contains “{searched}”."
      action={{ text: 'Clear search', onChoose: () => setQuery({ search: undefined }) }}
    />
  {:else}
    <Table
      label="All settings"
      {columns}
      rows={found}
      getKey={({ key }) => key}
      {hasBelow}
      {below}
    />
  {/if}
</div>

<style>
  .search {
    max-width: 320px;
  }
</style>
