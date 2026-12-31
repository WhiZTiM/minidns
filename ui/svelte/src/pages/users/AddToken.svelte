<script lang="ts">
  import { isAtLeast, type Role } from '../../api/session'
  import { addToken } from '../../api/users'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Select from '../../ui/Select.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { roles } from './roles'

  interface Props {
    onAdded: (name: string, secret: string) => void
    onClose: () => void
  }
  let { onAdded, onClose }: Props = $props()

  const { me } = getFrame()
  const form = new FormState({ name: '', role: 'viewer' as Role, days: '365' })

  const lifetimes = [
    { value: '30', text: 'After 30 days' },
    { value: '90', text: 'After 90 days' },
    { value: '365', text: 'After a year' },
    { value: 'never', text: 'Never' },
  ]

  async function save() {
    let secret = ''
    const isSaved = await form.send(async ({ name, role, days }) => {
      secret = await addToken({ name: name.trim(), role, days: days === 'never' ? undefined : Number(days) })
    })
    if (isSaved) onAdded(form.values.name.trim(), secret)
  }
</script>

<Drawer title="Add a token" hasChanges={form.hasChanges} {onClose}>
  <Form submitText="Add token" save={form.save} onSubmit={save} onCancel={onClose}>
    <TextField
      label="What is it for?"
      autocomplete="off"
      placeholder="Such as backup script"
      bind:value={form.values.name}
      error={form.errors.name}
    />
    <RadioGroup
      label="It acts as {me.name}, with the role"
      options={roles.filter(({ value }) => isAtLeast(me, value))}
      bind:value={() => form.values.role, (chosen) => chosen && (form.values.role = chosen)}
      hint="Choose the lowest one that is enough."
    />
    <Select label="Expires" bind:value={form.values.days} options={lifetimes} />
  </Form>
</Drawer>
