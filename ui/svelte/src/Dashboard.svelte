<script lang="ts">
  import Activity from './components/Activity.svelte'
  import BusiestClients from './components/BusiestClients.svelte'
  import MostBlockedNames from './components/MostBlockedNames.svelte'
  import NeedsAttention from './components/NeedsAttention.svelte'
  import NodeList from './components/NodeList.svelte'
  import SitePanel from './components/SitePanel.svelte'
  import Verdict from './components/Verdict.svelte'
  import WhyDrawer from './components/WhyDrawer.svelte'
  import { isPhone } from './layout'
  import { getDashboard, type MockState, type NodeName, type Range } from './mockRedesign'
  import type { Summary } from './summary'

  let { state: mockState, summary }: { state: MockState; summary: Summary } = $props()

  let node = $state<NodeName>('all')
  let range = $state<Range>('24h')
  let explainedName = $state<string | null>(null)

  const dashboard = $derived(getDashboard(node, range))
  const explained = $derived(dashboard.topBlocked.find((blocked) => blocked.name === explainedName))
  const explain = (name: string) => (explainedName = name)
</script>

<main>
  <div class="top">
    <div class="status">
      <Verdict {summary} isFresh={mockState === 'fresh'} />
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

<WhyDrawer blocked={explained} {range} onClose={() => (explainedName = null)} />

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: var(--section-gap);
    max-width: calc(var(--content-width) + 64px);
    padding: 32px 32px 64px;
  }

  .top {
    display: grid;
    gap: 32px 48px;
    align-items: start;
  }

  .status {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .rankings {
    display: grid;
    gap: 40px 48px;
  }

  .rankings > :global(*) {
    min-width: 0;
  }

  @media (width >= 1120px) {
    .top {
      grid-template-columns: minmax(0, 1fr) var(--panel-width);
    }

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
    main {
      padding: 24px 16px 32px;
    }

    .rankings {
      gap: 32px;
    }
  }
</style>
