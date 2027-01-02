<script lang="ts">
  import AllowOrBlockForm from '../src/dns/AllowOrBlockForm.svelte'
  import QuerySteps from '../src/dns/QuerySteps.svelte'
  import WhyDrawer from '../src/dns/WhyDrawer.svelte'
  import Button from '../src/ui/Button.svelte'
  import CopyText from '../src/ui/CopyText.svelte'
  import EmptyState from '../src/ui/EmptyState.svelte'
  import ProgressSteps from '../src/ui/ProgressSteps.svelte'
  import Section from '../src/ui/Section.svelte'
  import type { Save } from '../src/ui/types'
  import Verdict from '../src/ui/Verdict.svelte'
  import Swatch from '../src/ui/Swatch.svelte'
  import { allowedQuery, blockedQuery, known, localQuery, longName } from './data'
  import Specimen from './Specimen.svelte'

  let isWhyOpen = $state(false)
  let save = $state<Save>()

  function closeWhy() {
    isWhyOpen = false
    save = undefined
  }
</script>

{#snippet reach()}Reach <code>192.0.2.5</code>{/snippet}
{#snippet joinable()}
  <div class="lines">
    On the new node, open Cluster and choose “Allow this node to be joined”. Or run this there:
    <CopyText label="Command" isLabelHidden text="minidns cluster joinable" />
  </div>
{/snippet}

<Specimen title="Verdict">
  <Verdict kind="warn" title="3 of 4 lists are up to date.">Trackers could not be fetched for 9 days.</Verdict>
  <Verdict title="minidns would ask upstream.">
    No local name and no list covers this name. Nothing has been sent yet.
    {#snippet actions()}<Button>Ask upstream now</Button>{/snippet}
  </Verdict>
</Specimen>

<Specimen title="Section">
  <Section title="Most blocked">
    {#snippet aside()}<a href="#queries">All blocked queries</a>{/snippet}
    <p>What belongs to it.</p>
  </Section>
  <Section title="Also needs attention" isQuiet><p>What belongs to it.</p></Section>
</Specimen>

<Specimen title="EmptyState">
  <EmptyState title="Nothing is blocked." action={{ text: 'Choose a list', href: '#add' }}>
    A blocklist is a list of names, such as those of ad servers.
  </EmptyState>
  <EmptyState
    kind="filtered"
    title="No blocked queries from Living room TV in the last hour."
    action={{ text: 'Clear filters', onChoose: () => {} }}
  />
  <EmptyState kind="failed" title="The query log could not be loaded." action={{ text: 'Retry', onChoose: () => {} }}>
    pi-1 did not answer within 10 seconds.
  </EmptyState>
</Specimen>

<Specimen title="ProgressSteps">
  <ProgressSteps
    steps={[
      { text: reach, state: 'done' },
      { text: 'Copy the settings to it', state: 'now', detail: '1,204 of 3,870 items' },
      { text: 'Start answering DNS there', state: 'waiting', detail: 'This does not interrupt DNS.' },
    ]}
  />
  <ProgressSteps
    steps={[
      { text: reach, state: 'done' },
      { text: 'Check that it is waiting to be joined', state: 'failed', detail: joinable },
      { text: 'Copy the settings to it', state: 'waiting' },
    ]}
  />
</Specimen>

<Specimen title="CopyText">
  <CopyText label="DNS server for your router" text="192.0.2.2" />
  <CopyText label="Token" text="mdns_EXAMPLE_{longName}" />
</Specimen>

<Specimen title="AllowOrBlockForm">
  <AllowOrBlockForm decision="block" name="ads.example.com" groups={known.groups} onDecide={() => {}} />
</Specimen>

<Specimen title="QuerySteps">
  <QuerySteps query={localQuery} />
  <QuerySteps query={allowedQuery} />
</Specimen>

<Specimen title="WhyDrawer">
  <div class="row"><Button onclick={() => (isWhyOpen = true)}>Why?</Button></div>
</Specimen>

{#if isWhyOpen}
  <WhyDrawer
    query={save?.kind === 'saved' ? allowedQuery : blockedQuery}
    asked="at 13:58:07 on pi-1, when the device asked for an address (type A)"
    groups={known.groups}
    {save}
    onDecide={() => (save = { kind: 'saved' })}
    onUndo={() => (save = undefined)}
    onClose={closeWhy}
  />
{/if}

<Specimen title="Swatch">
  <p class="row small"><Swatch color="var(--bar-answered)" />Answered</p>
  <p class="row small"><Swatch color="var(--danger-tint)" borderColor="var(--danger-line)" />No answer</p>
  <p class="row small"><Swatch color="var(--series-1)" isLine />pi-1</p>
</Specimen>
