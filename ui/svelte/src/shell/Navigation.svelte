<script lang="ts">
  import { route } from '../routing.svelte'

  // On a phone the menu closes when a page is chosen.
  let { onChoose }: { onChoose?: () => void } = $props()

  const sections = [
    {
      title: 'Activity',
      links: [
        { text: 'Query log', href: '/query-log' },
        { text: 'Lookup', href: '/lookup' },
      ],
    },
    {
      title: 'DNS',
      links: [
        { text: 'Local DNS', href: '/local-dns' },
        { text: 'Client groups', href: '/client-groups' },
        { text: 'Upstreams', href: '/upstreams' },
      ],
    },
    {
      title: 'Blocking',
      links: [
        { text: 'Blocklists', href: '/blocklists' },
        { text: 'Allowed and blocked', href: '/allowed-names' },
      ],
    },
    {
      title: 'System',
      links: [
        { text: 'Cluster', href: '/cluster' },
        { text: 'Settings', href: '/settings' },
      ],
    },
  ]

  // The page itself, or one below it.
  function isCurrent(href: string) {
    return route.path === href || route.path.startsWith(`${href}/`)
  }
</script>

{#snippet page(text: string, href: string)}
  <a {href} aria-current={isCurrent(href) ? 'page' : undefined} onclick={onChoose}>{text}</a>
{/snippet}

<nav aria-label="Main">
  {@render page('Dashboard', '/')}
  {#each sections as section (section.title)}
    <div>
      <h3>{section.title}</h3>
      {#each section.links as link (link.href)}{@render page(link.text, link.href)}{/each}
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
