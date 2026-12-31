<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { getSetup } from '../../api/setup'
  import { getPublicResolvers, replaceResolvers, type FirstResolver } from '../../api/upstreams'
  import ResolverTest from '../../dns/ResolverTest.svelte'
  import { protocolNames, readHostName } from '../../dns/upstreams'
  import { FormState } from '../../formState.svelte'
  import { go } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Select from '../../ui/Select.svelte'
  import TextField from '../../ui/TextField.svelte'
  import SetupFrame from './SetupFrame.svelte'

  const nextHref = '/setup/blocking'

  const choices = load(async () => {
    const [{ currentResolver }, publicResolvers] = await Promise.all([getSetup(), getPublicResolvers()])
    return { currentResolver, publicResolvers }
  })
  const form = new FormState({
    from: 'router' as 'router' | 'public' | 'own',
    publicName: 'Resolver A',
    address: '',
    bootstrap: '',
  })

  const ownAddress = $derived(form.values.address.trim())
  const hostName = $derived(readHostName(ownAddress))
  const chosen = $derived.by((): FirstResolver | undefined => {
    if (!choices.data) return undefined
    const { currentResolver, publicResolvers } = choices.data
    const { from, publicName, bootstrap } = form.values
    if (from === 'public') return publicResolvers.find((resolver) => resolver.name === publicName)
    if (from === 'router') {
      return { name: 'Router or provider', address: currentResolver, protocol: 'plain', bootstrap: '' }
    }
    const protocol = ownAddress.startsWith('https://') ? 'https' : 'plain'
    return { name: 'My resolver', address: ownAddress, protocol, bootstrap: hostName ? bootstrap.trim() : '' }
  })

  async function save() {
    if (chosen && (await form.send(() => replaceResolvers(chosen)))) go(nextHref)
  }
</script>

{#snippet routerHint()}<code>{choices.data?.currentResolver}</code>, as now. They see every name you ask for.{/snippet}

<SetupFrame
  title="Where should minidns ask for names it does not know?"
  description="Names that are neither yours nor blocked are passed on to another DNS server. You can change this later
    under Upstreams."
  step={2}
>
  {#if choices.data}
    <Form
      submitText="Continue"
      save={form.outcome}
      cancelText="Skip"
      onSubmit={save}
      onCancel={() => go(nextHref)}
    >
      <RadioGroup
        label="Ask"
        isLabelHidden
        options={[
          { value: 'router', text: 'Your router or provider', hint: routerHint },
          { value: 'public', text: 'A public resolver', hint: 'Choose from a short list. The queries travel encrypted.' },
          { value: 'own', text: 'My own', hint: 'An address, or a link that starts with https://.' },
        ]}
        bind:value={form.values.from}
      />
      {#if form.values.from === 'public'}
        <Select
          label="Public resolver"
          options={choices.data.publicResolvers.map(({ name, protocol }) => ({
            value: name,
            text: name,
            detail: protocolNames[protocol],
          }))}
          bind:value={form.values.publicName}
        />
      {:else if form.values.from === 'own'}
        <TextField
          label="Address"
          isName
          autocomplete="off"
          placeholder="192.0.2.53"
          bind:value={form.values.address}
          error={form.errors.address}
        />
        {#if hostName}
          <TextField
            label="IP address of {hostName}"
            isName
            autocomplete="off"
            hint="minidns cannot ask itself for this name, so it needs one address to start with."
            bind:value={form.values.bootstrap}
            error={form.errors.bootstrap}
          />
        {/if}
      {/if}
      {#if chosen?.address}
        <ResolverTest address={chosen.address} isAutomatic={form.values.from !== 'own'} />
      {/if}
    </Form>
  {:else if choices.error}
    <EmptyState
      kind="failed"
      title="The resolvers could not be loaded."
      action={{ text: 'Retry', onChoose: choices.reload }}
    >
      {choices.error.message}
    </EmptyState>
  {:else}
    <LoadingRows />
  {/if}
</SetupFrame>
