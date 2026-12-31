<!-- Everyone can change their own password, whatever their role. -->
<script lang="ts">
  import { changePassword } from '../../api/users'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { passwordHint } from '../../password'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import TextField from '../../ui/TextField.svelte'

  let { onClose }: { onClose: () => void } = $props()

  const { me } = getFrame()
  const form = new FormState({ current: '', next: '' })

  async function save() {
    if (!(await form.send(({ current, next }) => changePassword(current, next)))) return
    onClose()
    showToast({ text: 'Your password is changed. Use the new one from now on.' })
  }
</script>

<Drawer title="Your password" hasChanges={form.hasChanges} {onClose}>
  <p class="secondary">For {me.name}, who signs in as {me.role}.</p>
  <Form submitText="Change password" save={form.save} onSubmit={save} onCancel={onClose}>
    <!-- A password manager needs the name to find the password. -->
    <input type="text" autocomplete="username" value={me.name} hidden readonly />
    <TextField
      label="Password now"
      type="password"
      autocomplete="current-password"
      bind:value={form.values.current}
      error={form.errors.current}
    />
    <TextField
      label="New password"
      type="password"
      autocomplete="new-password"
      hint={passwordHint}
      bind:value={form.values.next}
      error={form.errors.next}
    />
  </Form>
</Drawer>
