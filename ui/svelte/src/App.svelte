<script lang="ts">
  import { getMockState } from './mockRedesign'
  import Dashboard from './pages/dashboard/Dashboard.svelte'
  import { blocking, runPauseClock } from './pause.svelte'
  import Search from './shell/Search.svelte'
  import Sidebar from './shell/Sidebar.svelte'
  import TopBar from './shell/TopBar.svelte'
  import { getSummary } from './summary'
  import { isPhone } from './ui/isPhone'

  const state = getMockState()
  const summary = $derived(getSummary(state, blocking.pause, blocking.now))

  runPauseClock()
</script>

<div class="shell">
  {#if !isPhone.current}<Sidebar {state} />{/if}
  <div class="page">
    <TopBar {state} {summary} />
    <Dashboard {state} {summary} />
    {#if isPhone.current}<div class="search"><Search placeholder="Check a name" /></div>{/if}
  </div>
</div>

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
</style>
