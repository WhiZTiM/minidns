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
    onSaved: () => Promise<void>
    onClose: () => void
  }
  let { setting, onSaved, onClose }: Props = $props()

  const frame = getFrame()

  // The name of the node whose value is typed.
  let editedNode = $state<string>()

  const columns: Column<ClusterNode>[] = [
    { title: 'Node', kind: 'name', text: ({ name }) => name, width: 20, phone: 'title' },
    { title: 'Value', cell: value, width: 20, phone: 'title-end' },
    { title: 'Comes from', cell: source, width: 32, phone: 'second' },
    { title: 'Change', kind: 'action', cell: change },
  ]

  function edit(name?: string) {
    leave(() => (editedNode = name))
  }

  async function finish(text: string) {
    editedNode = undefined
    await onSaved()
    showToast({ text })
  }

  async function remove(name: string) {
    try {
      await saveNodeValue(setting.key, name)
      await finish(`${name} uses the value for all nodes.`)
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
{#snippet change({ name }: ClusterNode)}
  {#if setting.nodeValues?.[name] !== undefined}
    <Button look="link" aria-label="Use {describeValue(getValue(setting), setting)} on {name}" onclick={() => remove(name)}>
      Use {describeValue(getValue(setting), setting)}
    </Button>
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
