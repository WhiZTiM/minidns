<script lang="ts">
  import { addClientGroup, deleteClientGroup, updateClientGroup, type ClientGroup } from '../../api/clientGroups'
  import type { Client } from '../../dns/clients'
  import Dialog from '../../ui/Dialog.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import Section from '../../ui/Section.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import GroupFields from './GroupFields.svelte'
  import { makeGroupForm, readSettings } from './groupForm'
  import UseList from './UseList.svelte'

  interface Props {
    // Left out to add one.
    group?: ClientGroup
    clients: Client[]
    isReadOnly: boolean
    onSaved: () => void
    onDeleted?: () => void
    onClose: () => void
  }
  let { group, clients, isReadOnly, onSaved, onDeleted, onClose }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = makeGroupForm(group?.name, clients)
  let isDeleting = $state(false)

  const useCount = $derived(group?.uses.length ?? 0)

  async function save() {
    if (group && !form.hasChanges) return onClose()
    const isSaved = await form.send((values) => {
      const settings = readSettings(values)
      return group ? updateClientGroup(group.id, settings) : addClientGroup(settings)
    })
    if (isSaved) onSaved()
  }

  function finishDeleting() {
    form.finish()
    onDeleted?.()
  }

  function stopDeleting() {
    isDeleting = false
  }
</script>

<Drawer
  kicker={group && 'Client group'}
  title={group?.name ?? 'Add a client group'}
  hasChanges={form.hasChanges}
  {onClose}
>
  <Form
    submitText={group ? 'Save' : 'Add group'}
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={group && { text: 'Delete group', kind: 'danger', onChoose: () => (isDeleting = true) }}
  >
    <GroupFields {form} id={group?.id} />
    {#if group && useCount > 0}
      <Section title="Used in" isQuiet>
        <UseList {group} />
        {#if !isReadOnly && useCount > 1}
          <p class="note small secondary">
            Changing the addresses changes {useCount === 2 ? 'both' : `all ${useCount}`} of these at once.
          </p>
        {/if}
      </Section>
    {/if}
  </Form>
</Drawer>

{#if group && isDeleting}
  {#if useCount > 0}
    <Dialog title="The group {group.name} is in use" kind="warn" cancelText="Close" onCancel={stopDeleting}>
      <p>Change or delete {useCount === 1 ? 'this' : `these ${useCount}`} first. Then the group can be deleted.</p>
      <UseList {group} />
    </Dialog>
  {:else}
    <DeleteDialog
      title="Delete {group.name}?"
      actionText="Delete group"
      onDelete={() => deleteClientGroup(group.id)}
      onDeleted={finishDeleting}
      onCancel={stopDeleting}
    >
      <p>Nothing uses this group. Its devices get what applies to everyone, as they do now.</p>
    </DeleteDialog>
  {/if}
{/if}

<style>
  .note {
    margin-top: 8px;
  }
</style>
