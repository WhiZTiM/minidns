<script lang="ts">
  import { route } from '../routing.svelte'
  import Icon, { type IconName } from '../ui/Icon.svelte'

  // On a phone the menu closes when a page is chosen.
  let { onChoose }: { onChoose?: () => void } = $props()

  const sections: { title: string; links: { text: string; href: string; icon: IconName }[] }[] = [
    {
      title: 'Activity',
      links: [
        { text: 'Query log', href: '/query-log', icon: 'scroll-text' },
        { text: 'Lookup', href: '/lookup', icon: 'search' },
      ],
    },
    {
      title: 'DNS',
      links: [
        { text: 'Local DNS', href: '/local-dns', icon: 'house' },
        { text: 'Client groups', href: '/client-groups', icon: 'monitor-smartphone' },
        { text: 'Upstreams', href: '/upstreams', icon: 'globe' },
      ],
    },
    {
      title: 'Blocking',
      links: [
        { text: 'Blocklists', href: '/blocklists', icon: 'shield-ban' },
        { text: 'Allowed and blocked', href: '/allowed-names', icon: 'list-checks' },
      ],
    },
    {
      title: 'System',
      links: [
        { text: 'Cluster', href: '/cluster', icon: 'network' },
        { text: 'Settings', href: '/settings', icon: 'settings' },
      ],
    },
  ]

  // The page itself, or one below it.
  function isCurrent(href: string) {
    return route.path === href || route.path.startsWith(`${href}/`)
  }
</script>

{#snippet page(text: string, href: string, icon: IconName)}
  <a {href} aria-current={isCurrent(href) ? 'page' : undefined} onclick={onChoose}><Icon name={icon} />{text}</a>
{/snippet}

<nav aria-label="Main">
  {@render page('Dashboard', '/', 'layout-dashboard')}
  {#each sections as section (section.title)}
    <div>
      <h3>{section.title}</h3>
      {#each section.links as link (link.href)}{@render page(link.text, link.href, link.icon)}{/each}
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
    gap: 8px;
    height: 2rem;
    /* Less at the end, so that "Allowed and blocked" has room for one line in a wider font too. */
    padding: 0 4px 0 8px;
    border-radius: var(--radius-control);
    text-decoration: none;
  }

  a > :global(svg) {
    color: var(--text-secondary);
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

  [aria-current] > :global(svg) {
    color: inherit;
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
