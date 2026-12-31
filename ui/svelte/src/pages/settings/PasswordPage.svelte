<!-- Everyone can change their own password, whatever their role. -->
<script lang="ts">
  import { isAtLeast } from '../../api/session'
  import { changePassword } from '../../api/users'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { passwordHint } from '../../password'
  import { askBeforeLeaving } from '../../routing.svelte'
  import Form from '../../ui/Form.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import TextField from '../../ui/TextField.svelte'

  const frame = getFrame()

  let form = $state.raw(new FormState({ current: '', next: '' }))

  askBeforeLeaving(() => form.hasChanges && 'Your password')

  async function save() {
    if (!(await form.send(({ current, next }) => changePassword(current, next)))) return
    form = new FormState({ current: '', next: '' })
    showToast({ text: 'Your password is changed. Use the new one from now on.' })
  }
</script>

<Page
  title="Your password"
  description="For {frame.me.name}, who signs in as {frame.me.role}."
  parents={isAtLeast(frame.me, 'admin') ? [{ text: 'Settings', href: '/settings' }] : []}
>
  <Form
    submitText="Change password"
    save={form.save}
    disabled={!form.hasChanges}
    onSubmit={save}
  >
    <!-- A password manager needs the name to find the password. -->
    <input type="text" autocomplete="username" value={frame.me.name} hidden readonly />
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
</Page>
