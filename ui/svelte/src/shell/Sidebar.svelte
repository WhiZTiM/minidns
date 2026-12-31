<script lang="ts">
  import type { Cluster } from '../api/cluster'
  import { describeServer } from '../summary'
  import Button from '../ui/Button.svelte'
  import Icon from '../ui/Icon.svelte'
  import { isSidebarCollapsed, toggleSidebar } from './collapse.svelte'
  import Navigation from './Navigation.svelte'
  import Tooltip from './Tooltip.svelte'

  let { cluster }: { cluster: Cluster } = $props()

  const id = $props.id()

  const isCollapsed = $derived(isSidebarCollapsed())
  const serverLines = $derived(describeServer(cluster))

  // On the root, because messages stand beside the sidebar. Before it is drawn, or it would move when the page loads.
  $effect.pre(() => {
    document.documentElement.dataset.sidebar = isCollapsed ? 'collapsed' : 'open'
  })
</script>

<aside class={{ collapsed: isCollapsed }}>
  <Tooltip text="minidns." isOff={!isCollapsed}>
    {#snippet control(props)}
      <a {...props} class="wordmark" href="/" aria-label="minidns.">
        <span>m</span><span class="word">inidns</span><span class="dot">.</span>
      </a>
    {/snippet}
  </Tooltip>
  <div class="pages"><Navigation {isCollapsed} /></div>
  <div class="bottom">
    <div class="server">
      <div {id} class="lines caption">
        {#each serverLines as line (line)}<p>{line}</p>{/each}
      </div>
      {#if isCollapsed}
        <div class="about">
          <Tooltip text={serverLines.join('\n')} opensOnTap>
            {#snippet control(props)}
              <Button {...props} look="borderless" icon="info" aria-label="About this server" aria-describedby={id} />
            {/snippet}
          </Tooltip>
        </div>
      {/if}
    </div>
    <Tooltip text="Expand navigation" isOff={!isCollapsed}>
      {#snippet control(props)}
        <button {...props} type="button" class="toggle" onclick={toggleSidebar}>
          <Icon name={isCollapsed ? 'right' : 'left'} />
          <span class="word">{isCollapsed ? 'Expand' : 'Collapse'} navigation</span>
        </button>
      {/snippet}
    </Tooltip>
  </div>
</aside>

<style>
  /* The icons stay where they are when it collapses. Only the words and the edge move. */
  aside {
    position: sticky;
    top: 0;
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: var(--sidebar-width);
    height: 100dvh;
    padding: 8px 0 10px;
    overflow: hidden;
    border-right: 1px solid var(--line);
    background: var(--sidebar);
  }

  .wordmark {
    flex: none;
    display: flex;
    align-items: center;
    height: var(--control-height);
    margin: 0 10px;
    padding: 0 10px;
    overflow: hidden;
    border-radius: var(--radius-control);
    font: 700 var(--type-section-title) var(--font-names);
    letter-spacing: -0.01em;
    text-decoration: none;
  }

  .wordmark:hover {
    background: var(--hover);
  }

  .collapsed .word {
    opacity: 0;
  }

  /* Over the six letters before it. */
  .collapsed .dot {
    transform: translateX(calc(-6ch + 0.06em));
  }

  /* In a low window only the pages scroll. */
  .pages {
    flex: 1;
    min-height: 0;
    padding: 4px 10px;
    overflow: hidden auto;
    scrollbar-width: thin;
  }

  .bottom {
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 10px 0;
    border-top: 1px solid var(--line);
  }

  .server {
    position: relative;
    min-height: var(--control-height);
  }

  /* As wide as in the open sidebar, so that the lines do not break anew while the width changes. */
  .lines {
    display: block;
    width: 167px;
    margin: 0 10px;
    font-size: 0.75rem;
    line-height: 1.125rem;
  }

  .collapsed .lines {
    visibility: hidden;
  }

  .about {
    position: absolute;
    bottom: -6px;
    left: 0;
  }

  /* With large text too, no wider than the sidebar. */
  .about > :global(button) {
    width: 36px;
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    height: var(--control-height);
    padding: 0 10px;
    overflow: hidden;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    text-align: left;
    cursor: pointer;
  }

  .toggle > .word {
    flex: none;
    width: 149px;
  }

  .bottom :global(svg) {
    color: var(--text-secondary);
  }

  /* A finger leaves the hover behind after a tap. */
  @media (hover: hover) {
    .toggle:hover {
      background: var(--hover);
    }
  }

  @media (prefers-reduced-motion: no-preference) {
    aside {
      transition: width 160ms ease-out;
    }

    .word {
      transition: opacity 100ms ease-out;
    }

    .dot {
      transition: transform 160ms ease-out;
    }
  }
</style>
