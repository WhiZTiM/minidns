<!-- What will be saved, in a sentence: "nas.home.example.com will be 192.0.2.10 for everyone." -->
<script lang="ts">
  import type { Answer } from '../../api/zones'
  import Status from '../../ui/Status.svelte'
  import { describeClients, makeOutcome, type Draft } from './draft'

  interface Props {
    name: string
    draft: Draft
    // The zone that is made with it.
    newZone?: string
    // The ids of answers that an earlier one takes the place of.
    neverUsed: number[]
    // The answers had different other records, and a draft has the same for all of them.
    isMadeSame: boolean
    // Why nothing can be saved yet.
    problem?: string
  }
  let { name, draft, newZone, neverUsed, isMadeSame, problem }: Props = $props()

  const parts = $derived.by(() => {
    const everyone = draft.answers.length === 1 ? 'everyone' : 'everyone else'
    return draft.answers
      .map((answer, index) => ({
        ...describe(makeOutcome(answer, [])),
        id: answer.id,
        clients: index === draft.answers.length - 1 ? everyone : describeClients(answer),
      }))
      .filter(({ id, clients }) => clients && !neverUsed.includes(id))
  })
  const unused = $derived(
    draft.answers.slice(0, -1).flatMap(({ id, clients }, index) => {
      if (clients.length === 0) return `Answer ${index + 1} has no clients yet, so nobody gets it.`
      return neverUsed.includes(id) ? `Answer ${index + 1} is never used.` : []
    }),
  )
  const newGroups = $derived(
    draft.answers.flatMap(({ clients }) =>
      clients.filter((client) => client.kind === 'new group').map((group) => group.name),
    ),
  )

  function describe({ action, records = {} }: Answer): { verb: string; words?: string; names: string[] } {
    if (action === 'nxdomain') return { verb: 'will not exist', names: [] }
    if (action === 'forward') return { verb: 'will be', words: 'the public answer', names: [] }
    if (records.CNAME) return { verb: 'will be', words: 'an alias of', names: records.CNAME }
    const addresses = [...(records.A ?? []), ...(records.AAAA ?? [])]
    return { verb: addresses.length > 0 ? 'will be' : 'will have no address', names: addresses }
  }

  function getSeparator(index: number, count: number) {
    if (index === 0) return ''
    if (index < count - 1) return ', '
    return count === 2 ? ' and ' : ', and '
  }
</script>

{#if problem}
  <p class="secondary">{problem}</p>
{:else}
  <strong class="caption only-wide">What will be saved</strong>
  <p>
    <code>{name}</code>
    {#each parts as part, index (part.id)}
      {#if index > 0}{index === parts.length - 1 ? ', and ' : ', '}{/if}
      {#if part.verb !== parts[index - 1]?.verb}{part.verb}{/if}
      {part.words}
      {#each part.names as address, place (address)}{getSeparator(place, part.names.length)}<code>{address}</code>{/each}
      for {part.clients}{/each}.
    {#if draft.others.length === 1}Its other record is saved with it.
    {:else if draft.others.length > 1}Its {draft.others.length} other records are saved with it.{/if}
    {#if newZone}The zone <code>{newZone}</code> is made with it.{/if}
    {#each newGroups as group (group)}The group {group} is made with it.{' '}{/each}
    {unused.join(' ')}
  </p>
  {#if isMadeSame}
    <Status kind="warn">
      The answers have different TXT, MX or SRV records now, and saving gives all of them the ones under “Advanced”.
    </Status>
  {/if}
{/if}
