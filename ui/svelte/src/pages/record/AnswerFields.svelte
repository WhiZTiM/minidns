<!-- What an opened answer of the list contains: who gets it, and what they get. -->
<script lang="ts">
  import ClientPicker from '../../dns/ClientPicker.svelte'
  import type { KnownClients } from '../../dns/clients'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { getClientsError, getValueError, type AnswerKind, type DraftAnswer, type OtherRecord } from './draft'

  interface Props {
    answer: DraftAnswer
    others: OtherRecord[]
    // For everyone else, so nobody is chosen.
    isLast: boolean
    known: KnownClients
    // The address that every query comes from, if there is only one.
    onlySource?: string
    // Groups of this answer without an IPv6 address, although their devices use IPv6.
    ipv4Groups: string[]
    isChecked: boolean
  }
  let { answer = $bindable(), others, isLast, known, onlySource, ipv4Groups, isChecked }: Props = $props()

  const kinds: { value: AnswerKind; text: string; hint: string }[] = [
    {
      value: 'addresses',
      text: 'These addresses',
      hint: 'IPv4 and IPv6 together. A device that asks for the kind you leave out gets an empty answer.',
    },
    { value: 'alias', text: 'Another name', hint: 'An alias. The client gets the other name’s address.' },
    {
      value: 'forward',
      text: 'The public answer',
      hint: 'Ask upstream, as if this name were not listed here. Blocking still applies.',
    },
    { value: 'nxdomain', text: 'Name does not exist', hint: 'The client is told there is no such name.' },
    { value: 'nodata', text: 'Empty answer (advanced)', hint: 'The name exists but has no address.' },
  ]

  const valueError = $derived(isChecked ? getValueError(answer, others) : undefined)
</script>

{#snippet clientsHint()}
  {#if onlySource}
    <Status kind="warn">
      All queries come from <code>{onlySource}</code>, your router, so minidns cannot tell clients apart. Everyone gets
      the last answer until devices ask minidns directly.
    </Status>
  {:else}
    Any one of these is enough.
    {#each ipv4Groups as group (group)}
      <Status kind="warn">
        {group} has no IPv6 address, but its devices use IPv6. A device that asks over IPv6 is not recognised as {group}.
      </Status>
    {/each}
  {/if}
{/snippet}

<div class="related">
  {#if !isLast}
    <ClientPicker
      label="Clients"
      bind:clients={answer.clients}
      bind:hasUnchosenText={answer.hasUnchosenClient}
      {known}
      canMakeGroup
      hint={clientsHint}
      error={isChecked ? getClientsError(answer) : undefined}
    />
  {/if}
  <RadioGroup label="Answer" bind:value={answer.kind as AnswerKind} options={kinds} />
  {#if answer.kind === 'addresses'}
    <TextField label="Addresses" isName bind:value={answer.addresses} error={valueError} />
  {:else if answer.kind === 'alias'}
    <TextField label="Other name" isName bind:value={answer.alias} error={valueError} />
  {/if}
</div>
