<script lang="ts">
  import { pages } from '../pageLinks'

  // On a phone the menu closes when a page is chosen.
  let { onChoose }: { onChoose?: () => void } = $props()

  const sections = [
    {
      title: 'Activity',
      links: [
        { text: 'Query log', href: pages.queryLog },
        { text: 'Lookup', href: pages.lookup },
      ],
    },
    {
      title: 'DNS',
      links: [
        { text: 'Local DNS', href: pages.localDNS },
        { text: 'Client groups', href: pages.clientGroups },
        { text: 'Upstreams', href: pages.upstreams },
      ],
    },
    {
      title: 'Blocking',
      links: [
        { text: 'Blocklists', href: pages.blocklists },
        { text: 'Allowed and blocked', href: pages.allowedNames },
      ],
    },
    {
      title: 'System',
      links: [
        { text: 'Cluster', href: pages.cluster },
        { text: 'Settings', href: pages.settings },
      ],
    },
  ]
</script>

<nav aria-label="Main">
  <a href={pages.dashboard} aria-current="page" onclick={onChoose}>Dashboard</a>
  {#each sections as section (section.title)}
    <div>
      <h3>{section.title}</h3>
      {#each section.links as link (link.text)}<a href={link.href} onclick={onChoose}>{link.text}</a>{/each}
    </div>
  {/each}
</nav>

<style>
  nav {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  div {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  h3 {
    padding: 0 8px 2px;
    color: var(--text-caption);
    font: 600 var(--type-caption) var(--font-text);
  }

  a {
    display: flex;
    align-items: center;
    height: 2rem;
    padding: 0 8px;
    border-radius: var(--radius-control);
    text-decoration: none;
  }

  a:hover,
  [aria-current] {
    background: var(--hover);
  }

  [aria-current] {
    outline: 1px solid transparent;
    outline-offset: -1px;
    font-weight: 600;
  }

  [aria-current]:focus-visible {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }

  @media (width < 768px) {
    nav {
      gap: 12px;
    }

    div {
      gap: 0;
    }

    h3 {
      padding: 4px 12px;
      font: 600 var(--type-small) var(--font-text);
    }

    a {
      height: var(--control-height);
      padding: 0 12px;
      font: 400 var(--type-control) var(--font-text);
    }
  }
</style>
