<script lang="ts">
  import { saveNodeValue, type Setting } from '../../api/settings'
  import { FormState } from '../../formState.svelte'
  import { askBeforeLeaving } from '../../routing.svelte'
  import Form from '../../ui/Form.svelte'
  import { getValue } from './values'
  import ValueField from './ValueField.svelte'

  interface Props {
    setting: Setting
    node: string
    onSaved: () => void
    onCancel: () => void
  }
  let { setting, node, onSaved, onCancel }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = new FormState({ value: getValue(setting) })

  askBeforeLeaving(() => form.hasChanges && `The value for ${node}`)

  async function save() {
    if (await form.send(({ value }) => saveNodeValue(setting.key, node, value.trim()))) onSaved()
  }
</script>

<Form
  submitText="Save for {node}"
  save={form.save}
  disabled={!form.hasChanges && 'Nothing has changed.'}
  onSubmit={save}
  {onCancel}
>
  <ValueField {setting} label="Value for {node}" bind:value={form.values.value} error={form.errors.value} />
</Form>
