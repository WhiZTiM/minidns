<!-- A group of resolvers, and how one of them is chosen. -->
<script lang="ts">
  import { addUpstreamGroup, deleteUpstreamGroup, updateUpstreamGroup } from '../../api/upstreams'
  import type { Strategy, UpstreamGroup, Upstreams } from '../../api/upstreams'
  import { nameRule } from '../../dns/upstreams'
  import { FormState } from '../../formState.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { strategies } from './describe'
  import ResolverOrder from './ResolverOrder.svelte'

  interface Props {
    // Left out to add one.
    group?: UpstreamGroup
    upstreams: Upstreams
    isReadOnly: boolean
    // With the id of a new group.
    onChanged: (newId?: string) => void
    onClose: () => void
  }
  let { group, upstreams, isReadOnly, onChanged, onClose }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = new FormState({
    name: group?.name ?? '',
    strategy: group?.strategy ?? ('fastest' as Strategy),
    resolverIds: group?.resolvers.map((resolver) => resolver.id) ?? [],
  })
  let isDeleting = $state(false)

  const rules = $derived(upstreams.rules.filter((rule) => rule.groupId === group?.id))

  async function save() {
    if (group && !form.hasChanges) return onClose()
    let newId: string | undefined
    const isSaved = await form.send(async (values) => {
      const settings = { ...values, name: values.name.trim() }
      if (group) await updateUpstreamGroup(group.id, settings)
      else newId = await addUpstreamGroup(settings)
    })
    if (isSaved) onChanged(newId)
  }

  function finishDeleting() {
    form.finish()
    onChanged()
  }

  function stopDeleting() {
    isDeleting = false
  }
</script>

<Drawer
  kicker={group && 'Group of resolvers'}
  title={group?.name ?? 'Add a group of resolvers'}
  hasChanges={form.hasChanges}
  {onClose}
>
  <Form
    submitText={group ? 'Save group' : 'Add group'}
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={group && { text: 'Delete group', kind: 'danger', onChoose: () => (isDeleting = true) }}
  >
    {#if !group}
      <p class="secondary">Routing rules send names to a group. Next you add its first resolver, and then a rule.</p>
    {/if}
    <TextField
      label="Name"
      placeholder="Office VPN"
      autocomplete="off"
      bind:value={form.values.name}
      error={form.errors.name}
    />
    <RadioGroup
      label="With more than one resolver, minidns asks"
      options={strategies}
      bind:value={form.values.strategy}
    />
    {#if group && group.resolvers.length > 1 && form.values.strategy === 'failover'}
      <ResolverOrder resolvers={group.resolvers} bind:ids={form.values.resolverIds} />
    {/if}
  </Form>
</Drawer>

{#if group && isDeleting}
  {#if group.id === upstreams.defaultId}
    <Dialog title="{group.name} is the default group" kind="warn" cancelText="Close" onCancel={stopDeleting}>
      <p>
        Every name that no rule sends elsewhere goes to it.
        {#if upstreams.groups.length > 1}
          <a href="/upstreams/rules/default">Choose another default group</a> first. Then this one can be deleted.
        {:else}
          minidns needs one group.
        {/if}
      </p>
    </Dialog>
  {:else if rules.length > 0}
    <Dialog title="The group {group.name} is in use" kind="warn" cancelText="Close" onCancel={stopDeleting}>
      <p>
        Change or delete {rules.length === 1 ? 'this rule' : `these ${rules.length} rules`} first. Then the group can
        be deleted.
      </p>
      <ul class="rows">
        {#each rules as rule (rule.id)}
          <li>Routing rule <a href="/upstreams/rules/{rule.id}">{nameRule(rule, group.name)}</a></li>
        {/each}
      </ul>
    </Dialog>
  {:else}
    <DeleteDialog
      title="Delete {group.name}?"
      actionText="Delete group"
      onDelete={() => deleteUpstreamGroup(group.id)}
      onDeleted={finishDeleting}
      onCancel={stopDeleting}
    >
      <p>
        No rule sends names to it.
        {#if group.resolvers.length > 0}
          {group.resolvers.length === 1 ? 'Its resolver goes' : `Its ${group.resolvers.length} resolvers go`} with it.
        {/if}
      </p>
    </DeleteDialog>
  {/if}
{/if}
