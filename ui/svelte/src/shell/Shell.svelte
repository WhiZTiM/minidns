<!-- The frame around a page: navigation, status and banners. The page comes when cluster and user are known. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { getCluster } from '../api/cluster'
  import { load } from '../api/load.svelte'
  import { poll } from '../api/poll.svelte'
  import { getMe } from '../api/session'
  import { setFrame } from '../frame'
  import { blocking, runPauseClock } from '../pause.svelte'
  import { getSummary } from '../summary'
  import { isPhone } from '../ui/isPhone'
  import Banners from './Banners.svelte'
  import Search from './Search.svelte'
  import Sidebar from './Sidebar.svelte'
  import TopBar from './TopBar.svelte'

  let { onReady, children }: { onReady: () => void; children: Snippet } = $props()

  const loaded = load(getCluster)
  const me = load(getMe)
  const cluster = $derived(loaded.data && { ...loaded.data, isLost: Boolean(loaded.error) })

  setFrame({
    get cluster() {
      return cluster!
    },
    get me() {
      return me.data!
    },
    reload,
  })
  const isReady = $derived(Boolean(cluster && me.data))
  $effect(() => {
    if (isReady) onReady()
  })

  runPauseClock()
  poll(5, reload)

  // The role may change too.
  async function reload() {
    await Promise.all([loaded.reload(), me.reload()])
  }
</script>

{#if cluster && me.data}
  <div class="shell">
    {#if !isPhone.current}<Sidebar {cluster} />{/if}
    <div class="page">
      <TopBar {cluster} me={me.data} summary={getSummary(cluster, blocking.pause, blocking.now)} />
      <Banners {cluster} me={me.data} />
      {@render children()}
      {#if isPhone.current}<div class="search"><Search placeholder="Check a name" /></div>{/if}
    </div>
  </div>
{/if}

<style>
  .shell {
    display: flex;
    min-height: 100vh;
  }

  .page {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .search {
    position: sticky;
    bottom: 0;
    margin-top: auto;
    padding: 8px 16px 12px;
    border-top: 1px solid var(--line);
    background: var(--page);
  }

  /* A form has its buttons there. */
  .page:has(:global(main form > footer)) .search {
    display: none;
  }
</style>
