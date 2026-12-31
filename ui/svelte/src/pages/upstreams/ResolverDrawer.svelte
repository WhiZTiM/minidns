<script lang="ts">
  import { deleteResolver, saveResolver, type Resolver, type Upstreams } from '../../api/upstreams'
  import ResolverTest from '../../dns/ResolverTest.svelte'
  import { protocolNames, readHostName, type Protocol } from '../../dns/upstreams'
  import { formatMinutes } from '../../format'
  import { FormState } from '../../formState.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Section from '../../ui/Section.svelte'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'

  interface Props {
    // Left out to add one.
    resolver?: Resolver
    // Where a new one goes.
    groupId: string
    upstreams: Upstreams
    isReadOnly: boolean
    onChanged: () => void
    onClose: () => void
  }
  let { resolver, groupId, upstreams, isReadOnly, onChanged, onClose }: Props = $props()

  const protocols: { value: Protocol; text: string; hint: string }[] = [
    {
      value: 'plain',
      text: protocolNames.plain,
      hint: 'Not encrypted. Others on the way can read which names are asked.',
    },
    { value: 'tls', text: protocolNames.tls, hint: 'Encrypted.' },
    { value: 'https', text: protocolNames.https, hint: 'Encrypted, and looks like ordinary web traffic.' },
  ]

  // svelte-ignore state_referenced_locally
  const form = new FormState({
    name: resolver?.name ?? '',
    address: resolver?.address ?? '',
    protocol: resolver?.protocol ?? 'plain',
    bootstrap: resolver?.bootstrap ?? '',
    groupId,
  })
  let isDeleting = $state(false)

  const address = $derived(form.values.address.trim())
  const hostName = $derived(readHostName(address))
  const group = $derived(upstreams.groups.find(({ id }) => id === groupId)!)
  const isGroupUsed = $derived(
    group.id === upstreams.defaultId || upstreams.rules.some((rule) => rule.groupId === group.id),
  )
  const isNeeded = $derived(isGroupUsed && group.resolvers.length === 1)

  function setAddress(typed: string) {
    form.values.address = typed
    if (typed.trim().startsWith('https://')) form.values.protocol = 'https'
  }

  async function save() {
    if (resolver && !form.hasChanges) return onClose()
    const isSaved = await form.send((values) => {
      const bootstrap = hostName ? values.bootstrap.trim() : ''
      return saveResolver({ ...values, name: values.name.trim(), address, bootstrap }, resolver?.id)
    })
    if (isSaved) onChanged()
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
  kicker={resolver && `Resolver in the group ${group.name}`}
  title={resolver?.name ?? 'Add a resolver'}
  hasChanges={form.hasChanges}
  {onClose}
>
  <Form
    submitText={resolver ? 'Save resolver' : 'Add resolver'}
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={resolver && { text: 'Delete resolver', kind: 'danger', onChoose: () => (isDeleting = true) }}
  >
    <TextField
      label="Name"
      placeholder="Resolver A"
      autocomplete="off"
      bind:value={form.values.name}
      error={form.errors.name}
    />
    <TextField
      label="Address"
      isName
      autocomplete="off"
      placeholder="192.0.2.53"
      hint="An address or a host name. For DNS over HTTPS, the whole address that starts with https://."
      bind:value={() => form.values.address, setAddress}
      error={form.errors.address}
    />
    {#if !isReadOnly && address}
      <ResolverTest resolver={{ ...form.values, address, bootstrap: form.values.bootstrap.trim() }} />
    {/if}
    <RadioGroup label="Asked with" options={protocols} bind:value={form.values.protocol} />
    {#if hostName}
      <TextField
        label="IP address of {hostName}"
        isName
        autocomplete="off"
        placeholder="192.0.2.53"
        hint="minidns cannot ask itself for this name, so it needs one address to start with."
        bind:value={form.values.bootstrap}
        error={form.errors.bootstrap}
      />
    {/if}
    {#if upstreams.groups.length > 1}
      <Select
        label="Group"
        options={upstreams.groups.map(({ id, name }) => ({ value: id, text: name }))}
        bind:value={form.values.groupId}
        error={form.errors.groupId}
      />
    {/if}
    {#if resolver}
      <Section title={resolver.seenBy.length > 1 ? 'What each node sees' : 'State'} isQuiet>
        <dl class="facts">
          {#each resolver.seenBy as view (view.node)}
            <div>
              <dt><code>{view.node}</code></dt>
              <dd>
                {#if view.state === 'answering'}
                  <Status kind="ok">Answering, typically in {view.tookMs} ms</Status>
                {:else if view.state === 'silent'}
                  <Status kind="bad">No answer for {formatMinutes(view.minutes)}</Status>
                {:else}
                  <span class="secondary">
                    Not known. {view.node} has not answered for {formatMinutes(view.minutes)}.
                  </span>
                {/if}
              </dd>
            </div>
          {/each}
        </dl>
      </Section>
    {/if}
  </Form>
</Drawer>

{#if resolver && isDeleting}
  {#if isNeeded}
    <Dialog
      title="{resolver.name} is the only resolver in {group.name}"
      kind="warn"
      cancelText="Close"
      onCancel={stopDeleting}
    >
      <p>Without it, names that go to this group would not be answered. Add another resolver to the group first.</p>
    </Dialog>
  {:else}
    <DeleteDialog
      title="Delete {resolver.name}?"
      actionText="Delete resolver"
      onDelete={() => deleteResolver(resolver.id)}
      onDeleted={finishDeleting}
      onCancel={stopDeleting}
    >
      <p>
        {#if group.resolvers.length > 1}The other resolvers of {group.name} are asked instead.
        {:else}No rule sends names to the group {group.name}, so nothing else changes.{/if}
      </p>
    </DeleteDialog>
  {/if}
{/if}
