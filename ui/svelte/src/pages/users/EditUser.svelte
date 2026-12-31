<script lang="ts">
  import { deleteUser, saveUser, type User } from '../../api/users'
  import { formatAge } from '../../format'
  import { FormState } from '../../formState.svelte'
  import { getFrame } from '../../frame'
  import { passwordHint } from '../../password'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { canGrant, findRole, roles } from './roles'

  interface Props {
    user: User
    users: User[]
    // Says what happened.
    onDone: (text: string) => void
    onClose: () => void
  }
  let { user, users, onDone, onClose }: Props = $props()

  const { me } = getFrame()
  // svelte-ignore state_referenced_locally
  const form = new FormState({ role: user.role, password: '' })

  let asked = $state<'demote' | 'delete'>()

  const isReadOnly = $derived(!canGrant(me, user.role))
  const isMe = $derived(user.name === me.name)
  const isLastRoot = $derived(user.role === 'root' && users.filter(({ role }) => role === 'root').length === 1)
  const isDemoted = $derived(user.role === 'root' && form.values.role !== 'root')
  const newRole = $derived(form.values.role)

  function submit() {
    if (!form.hasChanges) return onClose()
    if (isDemoted) asked = 'demote'
    else save()
  }

  async function save() {
    const isSaved = await form.send(({ role, password }) =>
      saveUser(user.name, { role, password: password || undefined }),
    )
    // If it was refused, the form says why.
    stopAsking()
    if (isSaved) onDone(`Saved ${user.name}.`)
  }

  function finishDeleting() {
    form.finish()
    onDone(`Deleted ${user.name}.`)
  }

  function stopAsking() {
    asked = undefined
  }
</script>

<Drawer kicker="User" title={user.name} isName hasChanges={form.hasChanges} {onClose}>
  <div class="lines">
    <dl class="facts">
      <div><dt>Last signed in</dt><dd>{user.lastSignIn ? formatAge(user.lastSignIn) : 'Never'}</dd></div>
    </dl>
    {#if isMe}<div class="row"><Button href="/settings/password">Change your password</Button></div>{/if}
  </div>
  <Form
    submitText="Save"
    save={form.save}
    {isReadOnly}
    onSubmit={submit}
    onCancel={onClose}
    other={isMe || isLastRoot ? undefined : { text: 'Delete user', kind: 'danger', onChoose: () => (asked = 'delete') }}
  >
    {#if isLastRoot && !isReadOnly}
      <p class="secondary">
        {isMe ? 'You are' : `${user.name} is`} the only root user, so the role stays. Make someone else root first.
      </p>
    {:else}
      <RadioGroup
        label="Role"
        options={isReadOnly ? roles : roles.filter(({ value }) => canGrant(me, value))}
        bind:value={() => form.values.role, (chosen) => chosen && (form.values.role = chosen)}
      />
    {/if}
    {#if isReadOnly}
      <p class="secondary">Only root can change an admin or a root user.</p>
    {:else if !isMe}
      <TextField
        label="New password"
        type="password"
        autocomplete="new-password"
        hint="{passwordHint} Left empty, the password stays as it is."
        bind:value={form.values.password}
        error={form.errors.password}
      />
    {/if}
  </Form>
</Drawer>

{#if asked === 'demote'}
  <Dialog
    title="Take root from {user.name}?"
    nameToType={user.name}
    action={{ text: 'Take root', kind: 'danger', onChoose: save }}
    onCancel={stopAsking}
  >
    <p>
      {isMe ? 'You' : user.name} will no longer be able to add or remove nodes, settle conflicts, leave safe mode or
      change admins. {isMe ? 'You stay' : `${user.name} stays`} signed in, as {newRole === 'viewer' ? 'a' : 'an'}
      {newRole}.
    </p>
  </Dialog>
{:else if asked === 'delete'}
  <DeleteDialog
    title="Delete the user {user.name}?"
    nameToType={canGrant({ ...me, role: 'admin' }, user.role) ? undefined : user.name}
    actionText="Delete user"
    onDelete={() => deleteUser(user.name)}
    onDeleted={finishDeleting}
    onCancel={stopAsking}
  >
    <p>
      {user.name} ({findRole(user.role).text.toLowerCase()}) is signed out everywhere and cannot sign in again. The
      tokens of {user.name} stop working too.
    </p>
  </DeleteDialog>
{/if}
