<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import { deleteRule, saveRule, type RoutingRule, type Upstreams } from '../../api/upstreams'
  import ClientPicker from '../../dns/ClientPicker.svelte'
  import { nameRule } from '../../dns/upstreams'
  import { FormState } from '../../formState.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import { describeRule } from './describe'
  import GroupSelect from './GroupSelect.svelte'

  interface Props {
    // Left out to add one.
    rule?: RoutingRule
    // Where a new one leads.
    groupId: string
    upstreams: Upstreams
    isReadOnly: boolean
    onChanged: () => void
    onClose: () => void
  }
  let { rule, groupId, upstreams, isReadOnly, onChanged, onClose }: Props = $props()

  const domainMissing = 'Type a domain, or choose “Any name”.'

  const known = load(getKnownClients)
  // svelte-ignore state_referenced_locally
  const form = new FormState({
    names: rule && !rule.domain ? ('any' as const) : ('domain' as 'any' | 'domain'),
    domain: rule?.domain ?? '',
    clients: rule?.clients ?? [],
    groupId,
  })
  let isDeleting = $state(false)

  const domain = $derived(form.values.names === 'domain' ? form.values.domain.trim().toLowerCase() : '')
  const isDomainMissing = $derived(form.values.names === 'domain' && !domain)

  function nameGroup(id: string) {
    // Someone else may delete it while the drawer is open.
    return upstreams.groups.find((group) => group.id === id)?.name ?? 'a deleted group'
  }

  async function save() {
    if (rule && !form.hasChanges) return onClose()
    if (isDomainMissing) {
      form.refuse({ domain: domainMissing })
      return
    }
    const isSaved = await form.send(({ clients, groupId }) => saveRule({ domain, clients, groupId }, rule?.id))
    if (isSaved) onChanged()
  }

  function finishDeleting() {
    form.finish()
    onChanged()
  }
</script>

{#snippet summary()}
  {isDomainMissing
    ? domainMissing
    : describeRule({ domain, clients: form.values.clients }, nameGroup(form.values.groupId))}
{/snippet}

<Drawer
  kicker={rule && 'Routing rule'}
  title={rule ? nameRule(rule, nameGroup(rule.groupId)) : 'Add a routing rule'}
  hasChanges={form.hasChanges}
  {onClose}
>
  <Form
    submitText={rule ? 'Save rule' : 'Add rule'}
    save={form.save}
    {summary}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={rule && { text: 'Delete rule', kind: 'danger', onChoose: () => (isDeleting = true) }}
  >
    <RadioGroup
      label="Names"
      options={[
        { value: 'any', text: 'Any name' },
        { value: 'domain', text: 'A domain and the names below it' },
      ]}
      bind:value={form.values.names}
    />
    {#if form.values.names === 'domain'}
      <TextField
        label="Domain"
        isName
        autocomplete="off"
        placeholder="corp.example.com"
        bind:value={form.values.domain}
        error={form.errors.domain}
      />
    {/if}
    <ClientPicker
      label="Asked by"
      canMakeGroup
      hint="Leave empty for everyone."
      bind:clients={form.values.clients}
      bind:hasUnchosenText={form.hasUnchosenText}
      known={known.data ?? { groups: [], devices: [] }}
      error={form.errors.clients}
    />
    <GroupSelect {upstreams} bind:groupId={form.values.groupId} />
  </Form>
</Drawer>

{#if rule && isDeleting}
  <DeleteDialog
    title="Delete the rule {nameRule(rule, nameGroup(rule.groupId))}?"
    actionText="Delete rule"
    onDelete={() => deleteRule(rule.id)}
    onDeleted={finishDeleting}
    onCancel={() => (isDeleting = false)}
  >
    <p>These names go where the next rule that fits sends them, or to {nameGroup(upstreams.defaultId)}.</p>
  </DeleteDialog>
{/if}
