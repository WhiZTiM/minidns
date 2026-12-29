<script lang="ts">
  import Dashboard from './Dashboard.svelte'
  import PhoneMenu from './components/PhoneMenu.svelte'
  import SearchField from './components/SearchField.svelte'
  import SidebarContent from './components/SidebarContent.svelte'
  import TopBar from './components/TopBar.svelte'
  import { isPhone } from './layout'
  import { getMockState } from './mockRedesign'
  import { blocking, runPauseClock } from './pause.svelte'
  import { getSummary } from './summary'

  const state = getMockState()
  const summary = $derived(getSummary(state, blocking.pause, blocking.now))

  runPauseClock()
</script>

<div class="shell">
  {#if !isPhone.current}
    <aside><SidebarContent {state} /></aside>
  {/if}
  <div class="page">
    <TopBar {summary}>
      {#snippet menu()}<PhoneMenu {state} />{/snippet}
    </TopBar>
    <Dashboard {state} {summary} />
    {#if isPhone.current}
      <div class="search"><SearchField placeholder="Check a name" /></div>
    {/if}
  </div>
</div>

<style>
  .shell {
    display: flex;
    min-height: 100vh;
  }

  aside {
    flex: none;
    display: flex;
    flex-direction: column;
    width: var(--sidebar-width);
    border-right: 1px solid var(--line);
    background: var(--side);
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
    background: var(--bg);
  }
</style>
