<!-- Which answer a client gets, with the changes that are not saved yet. The server works it out. -->
<script lang="ts">
  import type { Answer } from '../../api/zones'
  import { formatNames } from '../../format'
  import Table, { type Column } from '../../ui/Table.svelte'
  import TextField from '../../ui/TextField.svelte'
  import AnswerText from './AnswerText.svelte'
  import type { Check, Outcome } from './check'
  import { describeClients, makeOutcome, type DraftAnswer } from './draft'

  interface Props {
    // The address of a client. Empty for the device that shows this page.
    client: string
    clientError?: string
    answers: DraftAnswer[]
    // Undefined while something in the answers has to be corrected.
    check?: Check
  }
  let { client = $bindable(), clientError, answers, check }: Props = $props()

  const columns: Column<Outcome>[] = [
    { title: 'A client of each answer', cell: exampleClient, width: 50, phone: 'title' },
    { title: 'Gets', cell: outcome, phone: 'title-end' },
  ]

  // An answer that was removed since the check has no place any more.
  const examples = $derived(check?.examples.filter(({ id }) => findPlace(id) >= 0))
  const place = $derived(check ? findPlace(check.client.id) : -1)
  const hint = $derived.by(() => {
    if (!check || clientError) return undefined
    const { address, groups } = check.client
    const membership = groups.length > 0 ? `n ${formatNames(groups)}` : 'n no group'
    return client.trim() ? `I${membership}` : `This device, ${address}, i${membership}`
  })

  function findPlace(id: number) {
    return answers.findIndex((answer) => answer.id === id)
  }

  // On a phone this stands in the form of the name.
  function keepForm(event: KeyboardEvent) {
    if (event.key === 'Enter' && !event.ctrlKey && !event.metaKey) event.preventDefault()
  }
</script>

{#snippet exampleClient({ id, address }: Outcome)}
  {const answer = $derived(findPlace(id))}
  {answer === answers.length - 1 ? 'Everyone else' : describeClients(answers[answer])}
  <span class="second-line secondary"><code>{address}</code></span>
{/snippet}
{#snippet outcome({ id }: Outcome)}
  {const given = $derived(makeOutcome(answers[findPlace(id)], []))}
  {#if given.records?.A || given.records?.AAAA}
    {#each [...(given.records.A ?? []), ...(given.records.AAAA ?? [])] as address (address)}
      <span class="second-line"><code>{address}</code></span>
    {/each}
    {#if !given.records.A}<span class="second-line small secondary">no IPv4 address</span>{/if}
    {#if !given.records.AAAA}<span class="second-line small secondary">no IPv6 address</span>{/if}
  {:else}
    <AnswerText answer={given} />
    {#if given.action === 'forward'}<span class="second-line small secondary">asked upstream</span>{/if}
  {/if}
{/snippet}

{#snippet sentence({ action, records = {} }: Answer)}
  {#if action === 'nxdomain'}the name does not exist.
  {:else if action === 'nodata'}an empty answer.
  {:else if action === 'forward'}the public answer, asked upstream.
  {:else if records.CNAME}an alias of <code>{records.CNAME[0]}</code>
  {:else}<AnswerText answer={{ records }} />{/if}
{/snippet}

{#if answers.length === 1}
  <p class="secondary">Everyone gets this answer.</p>
{:else}
  <div class="related">
    <TextField
      label="As client"
      isName
      placeholder="This device"
      bind:value={client}
      {hint}
      error={clientError}
      onkeydown={keepForm}
    />
    {#if check && examples}
      <div>
        <p role="status" class="result">
          {#if place >= 0 && !clientError}
            <strong>
              Gets {place === answers.length - 1 ? 'the answer for everyone else' : `answer ${place + 1}`}:
              {@render sentence(makeOutcome(answers[place], []))}
            </strong>
          {/if}
        </p>
        <Table label="A client of each answer" {columns} rows={examples} getKey={({ id }) => String(id)} />
      </div>
      <p class="small caption">This includes changes that are not saved yet.</p>
    {:else}
      <p class="small secondary">The result appears when the mistake in the answers is corrected.</p>
    {/if}
  </div>
{/if}

<style>
  .result {
    margin-bottom: 12px;
  }

  .second-line {
    display: block;
  }
</style>
