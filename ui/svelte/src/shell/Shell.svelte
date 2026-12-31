<!-- The frame around a page: navigation, status and banners. The page comes when cluster and user are known. -->
<script lang="ts">
  import { Tooltip } from 'bits-ui'
  import type { Snippet } from 'svelte'
  import { getBrokenLists } from '../api/blocklists'
  import { getCluster } from '../api/cluster'
  import { load } from '../api/load.svelte'
  import { poll } from '../api/poll.svelte'
  import { getMe } from '../api/session'
  import { setFrame } from '../frame'
  import { blocking, runPauseClock } from '../pause.svelte'
  import { getStatus } from '../summary'
  import { isPhone } from '../ui/isPhone'
  import Banners from './Banners.svelte'
  import Search from './Search.svelte'
  import Sidebar from './Sidebar.svelte'
  import TopBar from './TopBar.svelte'

  let { onReady, children }: { onReady: () => void; children: Snippet } = $props()

  const loaded = load(getCluster)
  const me = load(getMe)
  const brokenLists = load(getBrokenLists)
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
    await Promise.all([loaded.reload(), me.reload(), brokenLists.reload()])
  }
</script>

{#if cluster && me.data}
  <Tooltip.Provider delayDuration={250} ignoreNonKeyboardFocus>
    <div class="shell">
      {#if !isPhone.current}<Sidebar {cluster} />{/if}
      <div class="page">
        <TopBar
          {cluster}
          me={me.data}
          status={getStatus(cluster, blocking.pause, brokenLists.data ?? [])}
          brokenLists={brokenLists.data ?? []}
        />
        <div class="content">
          <Banners {cluster} me={me.data} />
          {@render children()}
          {#if isPhone.current}<div class="search"><Search placeholder="Check a name" /></div>{/if}
        </div>
      </div>
    </div>
  </Tooltip.Provider>
{/if}

<style>
  .shell {
    display: flex;
    min-height: 100vh;
    background: var(--sidebar);
  }

  .page {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  /* The sidebar and the bar are one surface around it, with a round corner where they meet. */
  .content {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    /* Its line stands on the last pixel of the sidebar. */
    margin-left: -1px;
    overflow: clip;
    border: 1px solid var(--line);
    border-width: 1px 0 0 1px;
    border-top-left-radius: var(--radius-page);
    background: var(--page);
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
  .content:has(:global(main form > footer)) .search {
    display: none;
  }

  /* There is no sidebar. */
  @media (width < 768px) {
    .content {
      margin-left: 0;
      border-left: 0;
      border-top-left-radius: 0;
    }
  }
</style>
