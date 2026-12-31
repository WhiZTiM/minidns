<script lang="ts">
  import { ApiError } from '../../api/api'
  import type { ClusterNode } from '../../api/cluster'
  import { saveNodeValue, type Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { leave } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import NodeValueForm from './NodeValueForm.svelte'
  import { openSetting } from './openSetting'
  import Value from './Value.svelte'
  import { describeValue, getValue } from './values'

  interface Props {
    setting: Setting
    // Two nodes changed it, and nobody has chosen yet.
    isLocked: boolean
    onSaved: () => Promise<void>
    onClose: () => void
  }
  let { setting, isLocked, onSaved, onClose }: Props = $props()

  const frame = getFrame()

  // The name of the node whose value is typed.
  let editedNode = $state<string>()

  const columns: Column<ClusterNode>[] = $derived([
    { title: 'Node', kind: 'name', text: ({ name }) => name, width: 20, phone: 'title' },
    { title: 'Value', cell: value, width: 20, phone: 'title-end' },
    { title: 'Comes from', cell: source, width: 32, phone: 'second' },
    ...(isLocked ? [] : [{ title: 'Change', kind: 'action' as const, cell: action }]),
  ])

  function edit(name?: string) {
    leave(() => (editedNode = name))
  }

  async function finish(text: string) {
    editedNode = undefined
    await onSaved()
    showToast({ text })
  }

  async function remove(name: string) {
    const { key, nodeValues } = setting
    await change(key, name, undefined, `${name} uses the value for all nodes.`, () =>
      change(key, name, nodeValues![name], `${name} uses its own value again.`),
    )
  }

  // Without a value the node uses the one for all nodes.
  async function change(key: string, name: string, value: string | undefined, text: string, onUndo?: () => void) {
    try {
      await saveNodeValue(key, name, value)
      await onSaved()
      showToast({ text, onUndo })
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

{#snippet value({ name }: ClusterNode)}
  {const own = $derived(setting.nodeValues?.[name])}
  {#if own === undefined}<Value {setting} value={getValue(setting)} />
  {:else}<strong><Value {setting} value={own} /></strong>{/if}
{/snippet}
{#snippet source({ name }: ClusterNode)}
  {#if setting.nodeValues?.[name] === undefined}<span class="secondary">Same as all nodes</span>
  {:else}Set for this node only{/if}
{/snippet}
{#snippet action({ name }: ClusterNode)}
  {#if setting.nodeValues?.[name] !== undefined}
    {const text = $derived(`Use ${describeValue(getValue(setting), setting)}`)}
    <Button look="link" aria-label="{text} on {name}" onclick={() => remove(name)}>{text}</Button>
  {:else if name !== editedNode}
    <Button look="link" aria-label="Set for this node, {name}" onclick={() => edit(name)}>Set for this node</Button>
  {/if}
{/snippet}
{#snippet below({ name }: ClusterNode)}
  <NodeValueForm {setting} node={name} onSaved={() => finish(`Saved for ${name}.`)} onCancel={() => edit()} />
{/snippet}

<div class="related">
  <Section title="On each node" isQuiet>
    <Table
      label="On each node"
      {columns}
      rows={frame.cluster.nodes}
      getKey={({ name }) => name}
      hasBelow={({ name }) => name === editedNode}
      {below}
    />
  </Section>
  <div class="row">
    <Button onclick={() => openSetting('edit', setting.key)}>Edit the value for all nodes</Button>
    <Button onclick={onClose}>Close</Button>
  </div>
</div>
