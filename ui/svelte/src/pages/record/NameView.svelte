<!-- One name, for a person who may not change it. -->
<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import { findZoneOf, type Answer, type LocalName, type Zone } from '../../api/zones'
  import type { KnownClients } from '../../dns/clients'
  import { getFrame } from '../../frame'
  import { formatAge } from '../../format'
  import Page from '../../ui/Page.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import { describeTtl } from '../local-dns/ttl'
  import AnswerText from './AnswerText.svelte'
  import { describeClients, readAnswer } from './draft'

  let { saved, zones, known }: { saved: LocalName; zones: Zone[]; known: KnownClients } = $props()

  const frame = getFrame()

  const zone = $derived(findZoneOf(saved.name, zones)!)
  const isAlone = $derived(saved.answers.length === 1)

  const columns: Column<Answer>[] = [
    { title: 'Clients', text: getClients, width: 40, phone: 'title' },
    { title: 'Answer', cell: outcome, phone: 'second' },
  ]

  function getClients({ clients }: Answer) {
    if (clients) return describeClients(readAnswer({ clients }, known))
    return isAlone ? 'Everyone' : 'Everyone else'
  }
</script>

{#snippet footer()}
  Devices remember an answer for {describeTtl(saved.ttl ?? zone.ttl)}. Changed by {saved.changedBy}
  {formatAge(saved.changedAt)}.
{/snippet}
{#snippet outcome(answer: Answer)}<AnswerText {answer} />{/snippet}

<Page
  title={saved.name}
  isName
  isReadOnly
  description={isAlone
    ? undefined
    : 'minidns reads the answers from the top and uses the first one that fits the client.'}
  parents={[
    { text: 'Local DNS', href: '/local-dns' },
    { text: zone.name, href: `/local-dns/${encodeURIComponent(zone.name)}`, isName: true },
  ]}
>
  {#if isInConflict(frame.cluster, 'name', saved.name)}<ConflictNote noun="name" />{/if}
  <Table label="Answers" {columns} rows={saved.answers} getKey={getClients} {footer} />
</Page>
