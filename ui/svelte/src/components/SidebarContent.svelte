<script lang="ts">
  import { servedBy, type MockState } from '../mockRedesign'
  import PageLink from './PageLink.svelte'

  let { state }: { state: MockState } = $props()

  const sections = [
    { title: 'Activity', pages: ['Query log', 'Lookup'] },
    { title: 'DNS', pages: ['Local DNS', 'Client groups', 'Upstreams'] },
    { title: 'Blocking', pages: ['Blocklists', 'Allowed and blocked'] },
    { title: 'System', pages: ['Cluster', 'Settings'] },
  ]
</script>

<div class="content">
  <PageLink class="wordmark">minidns.</PageLink>
  <nav aria-label="Main">
    <PageLink class="page-link" aria-current="page">Dashboard</PageLink>
    {#each sections as section (section.title)}
      <div>
        <h3>{section.title}</h3>
        {#each section.pages as page (page)}
          <PageLink class="page-link">{page}</PageLink>
        {/each}
      </div>
    {/each}
  </nav>
  <p>
    {#if state !== 'fresh'}
      Served by {servedBy.name}, a standby.<br />The primary is {servedBy.primary}.<br />
    {/if}
    Version {servedBy.version}
  </p>
</div>

<style>
  .content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 14px 12px 16px;
  }

  .content :global(a) {
    border-radius: var(--radius-control);
    color: var(--ink);
    text-decoration: none;
  }

  .content :global(a:hover),
  .content :global([aria-current]) {
    background: var(--hover);
  }

  .content :global(.wordmark) {
    align-self: flex-start;
    padding: 2px 8px;
    font-family: var(--font-names);
    font-size: var(--heading-size);
    font-weight: 700;
    letter-spacing: -0.01em;
  }

  nav {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  div > h3 {
    padding: 0 8px 2px;
    color: var(--ink3);
    font-size: var(--caption-size);
    line-height: var(--caption-line);
  }

  nav > div {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .content :global(.page-link) {
    display: flex;
    align-items: center;
    height: 32px;
    padding: 0 8px;
  }

  .content :global([aria-current]) {
    font-weight: 600;
  }

  p {
    margin-top: auto;
    padding: 0 8px;
    color: var(--ink3);
    font-size: var(--caption-size);
    line-height: 18px;
  }

  @media (width < 768px) {
    .content :global(.page-link) {
      height: var(--control-height);
    }
  }
</style>
