<script lang="ts">
  import { ApiError } from '../../api/api'
  import { isInConflict } from '../../api/cluster'
  import { saveSetting, type Setting } from '../../api/settings'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { leave } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import NodeValues from './NodeValues.svelte'
  import Value from './Value.svelte'
  import ValueField from './ValueField.svelte'
  import { describeSource, describeValue, getValue } from './values'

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
  const form = new FormState({ value: getValue(setting), nodeValues: setting.nodeValues ?? {} })
  // svelte-ignore state_referenced_locally
  if (typedValue) form.values.value = typedValue

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const isLocked = $derived(isInConflict(frame.cluster, 'setting', setting.key))
  const builtIn = $derived(describeValue(setting.builtIn, setting))

  function save() {
    if (!form.hasChanges) return onClose()
    return write((values) => {
      const value = values.value.trim()
      // A value that only a node changed stays built in.
      const isBuiltIn = setting.value === undefined && value === setting.builtIn
      const own = Object.entries(values.nodeValues).map(([node, typed]) => [node, typed.trim()])
      return saveSetting(setting.key, isBuiltIn ? undefined : value, setting.nodeValues && Object.fromEntries(own))
    })
  }

  function useBuiltIn() {
    const { key, value, nodeValues } = setting
    leave(() => write(() => saveSetting(key, undefined, nodeValues), () => undo(key, value, nodeValues)))
  }

  async function write(send: Parameters<typeof form.send>[0], onUndo?: () => void) {
    const { needsRestart } = setting
    if (!(await form.send(send))) return
    await onSaved()
    onClose()
    showToast({
      text: needsRestart ? 'Saved. It is used after minidns is restarted.' : 'Saved. Watching DNS for 60 seconds.',
      onUndo,
    })
  }

  async function undo(...before: Parameters<typeof saveSetting>) {
    try {
      await saveSetting(...before)
      await onSaved()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

<Drawer
  kicker="Setting"
  title={setting.common?.title ?? setting.key}
  isName={!setting.common}
  hasChanges={form.hasChanges}
  {onClose}
>
  <div class="related">
    {#if isLocked}<ConflictNote noun="setting" />{/if}
    <p class="secondary">{setting.description}</p>
    <div class="lines">
      <dl class="facts">
        {#if setting.common}<div><dt>Key</dt><dd><code>{setting.key}</code></dd></div>{/if}
        {#if setting.isReadOnly}<div><dt>Value</dt><dd><Value {setting} value={getValue(setting)} /></dd></div>{/if}
        <div><dt>Comes from</dt><dd>{describeSource(setting, isAlone)}</dd></div>
        {#if !setting.isReadOnly}
          <div>
            <dt>Built in</dt>
            <dd>
              <Value {setting} value={setting.builtIn} />{#if setting.builtInNote}, {setting.builtInNote}{/if}
            </dd>
          </div>
        {/if}
      </dl>
      {#if setting.value !== undefined}
        <div class="row">
          <Button disabled={isLocked} onclick={useBuiltIn}>
            Use {setting.options ? `“${builtIn}”` : builtIn}
          </Button>
        </div>
      {/if}
    </div>
  </div>
  {#if !setting.isReadOnly}
    <Form
      submitText="Save"
      save={form.save}
      disabled={isLocked && 'Choose which version to keep first.'}
      onSubmit={save}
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
      {#if setting.nodeValues && !isAlone}
        <NodeValues
          {setting}
          commonValue={form.values.value}
          bind:nodeValues={form.values.nodeValues}
          errors={form.errors}
          {isLocked}
        />
      {/if}
    </Form>
  {/if}
</Drawer>
