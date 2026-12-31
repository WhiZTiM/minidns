<script lang="ts">
  import { describeServer, type MockState } from '../mockRedesign'
  import { pages } from '../pageLinks'
  import Navigation from './Navigation.svelte'

  let { state }: { state: MockState } = $props()
</script>

<aside>
  <a class="wordmark" href={pages.dashboard}>minidns.</a>
  <Navigation />
  <div class="server caption">
    {#each describeServer(state) as line (line)}<p>{line}</p>{/each}
  </div>
</aside>

<style>
  aside {
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 20px;
    width: var(--sidebar-width);
    padding: 14px 12px 16px;
    border-right: 1px solid var(--line);
    background: var(--sidebar);
  }

  .wordmark {
    align-self: flex-start;
    padding: 2px 8px;
    border-radius: var(--radius-control);
    font: 700 var(--type-section-title) var(--font-names);
    letter-spacing: -0.01em;
    text-decoration: none;
  }

  .wordmark:hover {
    background: var(--hover);
  }

  .server {
    margin-top: auto;
    padding: 0 8px;
    font-size: 0.75rem;
    line-height: 1.125rem;
  }
</style>
