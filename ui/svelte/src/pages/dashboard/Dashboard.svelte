<script lang="ts">
  import type { ExplainedQuery } from '../../dns/queries'
  import WhyDrawer from '../../dns/WhyDrawer.svelte'
  import { formatTime } from '../../format'
  import {
    allowByHand,
    explainBlocked,
    getDashboard,
    groups,
    lastAsked,
    servedBy,
    type MockState,
    type NodeName,
    type Range,
  } from '../../mockRedesign'
  import type { Summary } from '../../summary'
  import { isPhone } from '../../ui/isPhone'
  import type { Save } from '../../ui/types'
  import Verdict from '../../ui/Verdict.svelte'
  import Activity from './Activity.svelte'
  import BusiestClients from './BusiestClients.svelte'
  import MostBlockedNames from './MostBlockedNames.svelte'
  import NeedsAttention from './NeedsAttention.svelte'
  import NodeList from './NodeList.svelte'
  import SetupAddress from './SetupAddress.svelte'
  import SitePanel from './SitePanel.svelte'

  let { state: mockState, summary }: { state: MockState; summary: Summary } = $props()

  let node = $state<NodeName>('all')
  let range = $state<Range>('24h')
  let explained = $state<ExplainedQuery>()
  let save = $state<Save>()

  const dashboard = $derived(getDashboard(node, range))

  function explain(name: string) {
    explained = explainBlocked(name)
    save = undefined
  }

  function allow(groupId?: string) {
    if (explained) explained = allowByHand(explained, groupId)
    save = { kind: 'saved' }
  }
</script>

{#snippet setupAddress()}<SetupAddress />{/snippet}

<main>
  <div class="columns">
    <div class="status">
      <Verdict
        kind={summary.mark}
        title={summary.verdict}
        isPageTitle
        actions={mockState === 'fresh' ? setupAddress : undefined}
      >
        {summary.sentence}
      </Verdict>
      {#if mockState !== 'fresh'}
        <!-- A phone shows the panel before the nodes. The order in the document follows what is seen. -->
        {#if isPhone.current}<SitePanel state={mockState} onExplain={explain} />{/if}
        <NodeList state={mockState} {range} />
      {/if}
      {#if mockState === 'degraded'}<NeedsAttention />{/if}
    </div>
    {#if mockState !== 'fresh' && !isPhone.current}
      <SitePanel state={mockState} onExplain={explain} />
    {/if}
  </div>

  <Activity {dashboard} state={mockState} bind:node bind:range />

  {#if mockState !== 'fresh'}
    <div class="rankings">
      <MostBlockedNames names={dashboard.topBlocked} onExplain={explain} />
      <BusiestClients clients={dashboard.topClients} />
    </div>
  {/if}
</main>

{#if explained}
  <WhyDrawer
    query={explained}
    asked="at {formatTime(Date.now() - lastAsked.minutesAgo * 60_000)} on {servedBy.name}"
    {groups}
    {save}
    onDecide={({ groupId }) => allow(groupId)}
    onClose={() => (explained = undefined)}
  />
{/if}

<style>
  .status {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .rankings {
    display: grid;
    gap: 40px 48px;
  }

  @media (width >= 1120px) {
    .rankings {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  /* The sections of the status column are 32 apart when the panel is below them. */
  @media (768px <= width < 1120px) {
    .status {
      gap: 32px;
    }
  }

  @media (width < 768px) {
    .rankings {
      gap: 32px;
    }
  }
</style>
