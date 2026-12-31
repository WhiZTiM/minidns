<!-- What everyone has to know, on every page. One at a time, and the others are one tap away. -->
<script lang="ts">
  import type { Cluster } from '../api/cluster'
  import { isAtLeast, type Me } from '../api/session'
  import { route } from '../routing.svelte'
  import Button from '../ui/Button.svelte'
  import Mark from '../ui/Mark.svelte'
  import { getBanners } from './banners'

  let { cluster, me }: { cluster: Cluster; me: Me } = $props()

  let isMoreOpen = $state(false)

  const banners = $derived(getBanners(cluster))
  const shown = $derived(isMoreOpen ? banners : banners.slice(0, 1))
  const others = $derived(cluster.nodes.filter((node) => node.name !== cluster.servedBy))

  // The UI of another node, at the port of this one.
  function getUIAddress(address: string) {
    const host = address.includes(':') ? `[${address}]` : address
    return `${location.protocol}//${host}${location.port && `:${location.port}`}`
  }
</script>

<!-- It is always there, so that a new banner is announced. -->
<div class="banners" aria-live={banners[0]?.isUrgent ? 'assertive' : 'polite'}>
  {#each shown as banner, index (banner.text)}
    <div class="banner">
      <p><Mark kind={banner.kind} /> <strong>{banner.text}</strong></p>
      <div class="end">
        {#if index === 0 && banners.length > 1}
          <Button look="link" aria-expanded={isMoreOpen} onclick={() => (isMoreOpen = !isMoreOpen)}>
            {isMoreOpen ? 'Show one' : `and ${banners.length - 1} more`}
          </Button>
        {/if}
        {#if cluster.isLost && index === 0}
          {#if others.length > 0}
            <span class="small secondary">Open another node:</span>
            {#each others as node (node.name)}
              <a class="small" href={getUIAddress(node.address)}><code>{node.address}</code></a>
            {/each}
          {/if}
        {:else if banner.role && !isAtLeast(me, banner.role)}
          <span class="small secondary">Ask an administrator</span>
        {:else if banner.action && banner.action.href !== route.path}
          <Button href={banner.action.href}>{banner.action.text}</Button>
        {/if}
      </div>
    </div>
  {/each}
</div>

<style>
  .banner {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 16px;
    min-height: calc(var(--control-height) + 17px);
    padding: 8px var(--page-edge);
    border-bottom: 1px solid var(--line-strong);
    background: var(--panel);
  }

  p {
    flex: 1 1 320px;
    display: flex;
    align-items: baseline;
    gap: 10px;
    text-wrap: pretty;
  }

  .end {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: 8px 16px;
    margin-left: auto;
  }

  .end:not(:has(*)) {
    display: none;
  }

  @media (width < 768px) {
    .banner {
      min-height: 0;
      padding-block: 10px;
    }

    p {
      flex-basis: 100%;
    }
  }
</style>
