<!-- The value on each node: the one for all nodes, or its own. -->
<script lang="ts">
  import { tick } from 'svelte'
  import type { Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import ValueField from './ValueField.svelte'

  interface Props {
    setting: Setting
    // What a new value starts with.
    commonValue: string
    // By the names of the nodes that have a value of their own.
    nodeValues: Record<string, string>
    errors: Record<string, string>
    // Two nodes changed it, and nobody has chosen yet.
    isLocked: boolean
  }
  let { setting, commonValue, nodeValues = $bindable(), errors, isLocked }: Props = $props()

  const { cluster } = getFrame()

  function setOwn(event: MouseEvent, node: string) {
    nodeValues = { ...nodeValues, [node]: commonValue }
    focusRow(event)
  }

  function removeOwn(event: MouseEvent, node: string) {
    nodeValues = Object.fromEntries(Object.entries(nodeValues).filter(([name]) => name !== node))
    focusRow(event)
  }

  // The button that was pressed is gone then.
  async function focusRow(event: MouseEvent) {
    const row = (event.currentTarget as Element).closest('li')
    await tick()
    row?.querySelector<HTMLElement>('input:checked, input:not([type="radio"]), button')?.focus()
  }
</script>

<Section title="On each node" isQuiet>
  <ul class="rows">
    {#each cluster.nodes as { name } (name)}
      <li>
        {#if nodeValues[name] === undefined}
          <div class="same">
            <span><code>{name}</code> <span class="secondary">uses the value for all nodes</span></span>
            {#if !isLocked}
              <Button look="link" aria-label="Set for this node, {name}" onclick={(event) => setOwn(event, name)}>
                Set for this node
              </Button>
            {/if}
          </div>
        {:else}
          <div class="lines">
            <ValueField {setting} label="Value for {name}" bind:value={nodeValues[name]} error={errors[name]} />
            {#if !isLocked}
              <div class="small">
                <Button
                  look="link"
                  aria-label="Use the value for all nodes on {name}"
                  onclick={(event) => removeOwn(event, name)}
                >
                  Use the value for all nodes
                </Button>
              </div>
            {/if}
          </div>
        {/if}
      </li>
    {/each}
  </ul>
</Section>

<style>
  .same {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 4px 16px;
  }
</style>
