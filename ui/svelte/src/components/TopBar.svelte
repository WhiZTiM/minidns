<script lang="ts">
  import type { Snippet } from 'svelte'
  import { isPhone } from '../layout'
  import { user } from '../mockRedesign'
  import type { Summary } from '../summary'
  import { switchTheme, theme } from '../theme.svelte'
  import Icon from './Icon.svelte'
  import Mark from './Mark.svelte'
  import SearchField from './SearchField.svelte'

  let { summary, menu }: { summary: Summary; menu: Snippet } = $props()
</script>

<header>
  {#if isPhone.current}
    {@render menu()}
    <span class="wordmark">minidns.</span>
  {:else}
    <div class="search"><SearchField placeholder="Check a name, or find a client or group" /></div>
  {/if}
  <button class="plain-button status" type="button">
    <Mark kind={summary.mark} />{isPhone.current ? summary.shortStatus : summary.status}<Icon name="chevron" size={14} />
  </button>
  {#if !isPhone.current}
    <button
      class="plain-button icon-button"
      type="button"
      aria-label="Switch to the {theme.current === 'dark' ? 'light' : 'dark'} theme"
      onclick={switchTheme}
    >
      <Icon name={theme.current === 'dark' ? 'sun' : 'moon'} />
    </button>
    <button class="plain-button" type="button">
      {user.name}<span class="role">{user.role}</span><Icon name="chevron" size={14} />
    </button>
  {/if}
</header>

<style>
  header {
    display: flex;
    align-items: center;
    gap: 8px;
    /* The line at the bottom edge comes on top of the height. */
    box-sizing: content-box;
    height: var(--top-bar-height);
    padding: 0 20px 0 32px;
    border-bottom: 1px solid var(--line);
  }

  .search {
    flex: 0 1 360px;
    min-width: 0;
  }

  .status {
    margin-left: auto;
  }

  .role {
    color: var(--ink3);
  }

  .wordmark {
    font-family: var(--font-names);
    font-size: var(--heading-size);
    font-weight: 700;
    letter-spacing: -0.01em;
  }

  @media (width < 768px) {
    header {
      gap: 4px;
      padding: 0 8px 0 4px;
    }

    .status {
      padding: 0 8px;
    }
  }
</style>
