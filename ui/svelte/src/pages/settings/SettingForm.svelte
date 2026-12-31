<script lang="ts">
  import { saveSetting, type Setting } from '../../api/settings'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { askBeforeLeaving } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Form from '../../ui/Form.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import { openSetting } from './openSetting'
  import Value from './Value.svelte'
  import ValueField from './ValueField.svelte'
  import { describeValue, getValue } from './values'

  interface Props {
    setting: Setting
    // From another page: the value that is tried again.
    typedValue?: string
    onSaved: () => Promise<void>
    onClose: () => void
  }
  let { setting, typedValue, onSaved, onClose }: Props = $props()

  const frame = getFrame()

  // svelte-ignore state_referenced_locally
  const form = new FormState({ value: getValue(setting) })
  // svelte-ignore state_referenced_locally
  if (typedValue) form.values.value = typedValue

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const others = $derived(Object.entries(setting.nodeValues ?? {}))
  const builtIn = $derived(describeValue(setting.builtIn, setting))

  askBeforeLeaving(() => form.hasChanges && (setting.common?.title ?? setting.key))

  async function save(value?: string) {
    if (!(await form.send(() => saveSetting(setting.key, value)))) return
    onClose()
    await onSaved()
    showToast({
      text: setting.needsRestart
        ? 'Saved. It is used after minidns is restarted.'
        : 'Saved. Watching DNS for 60 seconds.',
    })
  }
</script>

<div class="related">
  <p class="small secondary">{setting.description} <code class="caption">{setting.key}</code></p>
  <Form
    submitText="Save"
    cancelText="Discard"
    save={form.save}
    disabled={!form.hasChanges && 'Nothing has changed.'}
    onSubmit={() => save(form.values.value.trim())}
    onCancel={onClose}
  >
    <ValueField
      {setting}
      label={isAlone ? 'Value' : 'Value for all nodes'}
      bind:value={form.values.value}
      error={form.errors.value}
    />
    {#if setting.needsRestart}
      <div class="small">
        <Status kind="warn">
          Needs a restart. {isAlone ? 'The new value is used' : 'Each node uses the new value'} after minidns is
          restarted{isAlone ? '' : ' there'}.
        </Status>
      </div>
    {/if}
    {#each others as [node, value] (node)}
      <p class="small secondary">
        {node} keeps its own value, <Value {setting} {value} />.
        <Button look="link" onclick={() => openSetting('nodes', setting.key)}>Show the nodes</Button>
      </p>
    {/each}
    {#if setting.value !== undefined}
      <div class="lines">
        <div><Button onclick={() => save()}>Use {setting.options ? `“${builtIn}”` : builtIn}</Button></div>
        <p class="small secondary">
          Removes your value. Built in is {builtIn}{setting.builtInNote ? `: ${setting.builtInNote}` : ''}.
        </p>
      </div>
    {/if}
  </Form>
</div>
