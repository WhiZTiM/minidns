<script lang="ts">
  import { ApiError } from '../../api/api'
  import { replaceResolvers, testResolver, type FirstResolver } from '../../api/upstreams'
  import ResolverTest from '../../dns/ResolverTest.svelte'
  import { protocolNames, readHostName } from '../../dns/upstreams'
  import { FormState } from '../../formState.svelte'
  import { go } from '../../routing.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Select from '../../ui/Select.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    // The address that this machine asks now.
    current: string
    publicResolvers: FirstResolver[]
    // What minidns asks now. After "Back" that is what was chosen.
    saved: FirstResolver
  }
  let { current, publicResolvers, saved }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = new FormState(getValues())
  // The resolver that did not answer. A person can take it nevertheless.
  let silent = $state<string>()

  const ownAddress = $derived(form.values.address.trim())
  const hostName = $derived(readHostName(ownAddress))
  const chosen = $derived.by((): FirstResolver => {
    const { from, publicName, bootstrap } = form.values
    if (from === 'public') return publicResolvers.find((resolver) => resolver.name === publicName)!
    if (from === 'router') return { name: 'Router or provider', address: current, protocol: 'plain', bootstrap: '' }
    const protocol = ownAddress.startsWith('https://') ? 'https' : 'plain'
    return { name: 'My resolver', address: ownAddress, protocol, bootstrap: hostName ? bootstrap.trim() : '' }
  })
  const isWarned = $derived(silent === JSON.stringify(chosen))

  function getValues() {
    const isPublic = publicResolvers.some((resolver) => resolver.name === saved.name)
    const isOwn = !isPublic && saved.address !== current
    return {
      from: isPublic ? 'public' : isOwn ? 'own' : ('router' as 'router' | 'public' | 'own'),
      publicName: isPublic ? saved.name : publicResolvers[0].name,
      address: isOwn ? saved.address : '',
      bootstrap: isOwn ? saved.bootstrap : '',
    }
  }

  async function save() {
    const isSaved = await form.send(async () => {
      if (!isWarned) await checkAnswer()
      await replaceResolvers(chosen)
    })
    if (isSaved) go('/setup/blocking')
  }

  async function checkAnswer() {
    const { tookMs } = await testResolver(chosen)
    if (tookMs) return
    silent = JSON.stringify(chosen)
    throw new ApiError('resolver_silent', `${chosen.address} does not answer. With it, no site would open.`)
  }
</script>

{#snippet routerHint()}<code>{current}</code>, as now. They can see every site that you open.{/snippet}

<Form submitText={isWarned ? 'Use it anyway' : 'Continue'} save={form.outcome} onSubmit={save}>
  <RadioGroup
    label="Ask"
    isLabelHidden
    options={[
      { value: 'router', text: 'Your router or internet provider', hint: routerHint },
      {
        value: 'public',
        text: 'A public DNS service',
        hint: 'Choose from a short list. Nobody on the way can read what you ask.',
      },
      { value: 'own', text: 'My own', hint: 'The address of a DNS server that you know.' },
    ]}
    bind:value={form.values.from}
  />
  {#if form.values.from === 'public'}
    <Select
      label="Service"
      options={publicResolvers.map(({ name, protocol }) => ({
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
      hint="An IP address, a host name, or a link that starts with https://."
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
  {#if chosen.address}
    <ResolverTest resolver={chosen} isAutomatic={form.values.from !== 'own'} />
  {/if}
</Form>
