<!-- A zone that is made: its name, and the one question that matters. Also part of adding the first name. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { checkPublic, type Unlisted } from '../../api/zones'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { isDomain, readName } from './names'

  interface Props {
    name: string
    // Empty until it is known what to propose, or chosen.
    unlisted: Unlisted | ''
    nameError?: string
    isChecked: boolean
  }
  let { name = $bindable(), unlisted = $bindable(), nameError, isChecked }: Props = $props()

  let settledName = $state('')
  let isChosen = false

  const check = load(async () => {
    const zone = settledName
    return isDomain(zone) ? { zone, ...(await checkPublic(zone)) } : undefined
  })
  const shown = $derived(check.data?.zone === readName(name) ? check.data : undefined)

  $effect(() => {
    const typed = readName(name)
    const timer = setTimeout(() => (settledName = typed), 300)
    return () => clearTimeout(timer)
  })

  $effect(() => {
    if (isChosen || !shown) return
    if (shown.isPublic === undefined) unlisted = ''
    else unlisted = shown.isPublic ? 'forward' : 'not_found'
  })
</script>

{#snippet note()}
  {#if shown?.isPublic}
    <Status kind="warn">
      <code>{shown.zone}</code> exists on the internet. If names that are not listed did not exist, its other names, such
      as <code>{shown.example}</code>, would stop working in your home.
    </Status>
  {:else if shown?.isPublic === false}
    <code>{shown.zone}</code> does not exist on the internet, so nothing else depends on it.
  {:else}
    minidns could not find out whether <code>{shown?.zone}</code> exists on the internet.
  {/if}
{/snippet}

<TextField label="Zone" isName bind:value={name} error={nameError} />
<RadioGroup
  label="A name in this zone that is not listed here"
  bind:value={
    () => unlisted,
    (chosen) => {
      isChosen = true
      unlisted = chosen
    }
  }
  options={[
    { value: 'not_found', text: 'Does not exist', hint: 'Right for a zone that only your home uses.' },
    {
      value: 'forward',
      text: 'Is looked up as usual',
      hint: 'Right for a domain that also exists on the internet: its other names go on working.',
    },
  ]}
  hint={shown && note}
  error={isChecked && !unlisted ? 'Choose one of the two.' : undefined}
/>
