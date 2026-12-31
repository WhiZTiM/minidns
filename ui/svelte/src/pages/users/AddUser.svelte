<script lang="ts">
  import type { Role } from '../../api/session'
  import { addUser } from '../../api/users'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { passwordHint } from '../../password'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { canGrant, roles } from './roles'

  let { onSaved, onClose }: { onSaved: (name: string) => void; onClose: () => void } = $props()

  const { me } = getFrame()
  const form = new FormState({ name: '', password: '', role: 'viewer' as Role })

  async function save() {
    const isSaved = await form.send((values) => addUser({ ...values, name: values.name.trim() }))
    if (isSaved) onSaved(form.values.name.trim())
  }
</script>

<Drawer title="Add a user" hasChanges={form.hasChanges} {onClose}>
  <Form submitText="Add user" save={form.save} onSubmit={save} onCancel={onClose}>
    <TextField
      label="Name"
      isName
      autocomplete="off"
      placeholder="A short name to sign in with"
      bind:value={form.values.name}
      error={form.errors.name}
    />
    <TextField
      label="Password"
      type="password"
      autocomplete="new-password"
      hint="{passwordHint} They can change it after they sign in."
      bind:value={form.values.password}
      error={form.errors.password}
    />
    <RadioGroup
      label="Role"
      options={roles.filter(({ value }) => canGrant(me, value))}
      bind:value={() => form.values.role, (chosen) => chosen && (form.values.role = chosen)}
    />
  </Form>
</Drawer>
