<script lang="ts">
  import type { Blocklist } from '../api/blocklists'
  import type { Cluster } from '../api/cluster'
  import type { Me } from '../api/session'
  import type { Status } from '../summary'
  import { getOtherTheme, switchTheme } from '../theme.svelte'
  import Button from '../ui/Button.svelte'
  import { isPhone } from '../ui/isPhone'
  import Menu from '../ui/Menu.svelte'
  import { showToast } from '../ui/showToast.svelte'
  import PhoneMenu from './PhoneMenu.svelte'
  import Search from './Search.svelte'
  import StatusPanel from './StatusPanel.svelte'

  interface Props {
    cluster: Cluster
    me: Me
    status: Status
    brokenLists: Blocklist[]
  }
  let { cluster, me, status, brokenLists }: Props = $props()

  const otherTheme = $derived(getOtherTheme())

  function signOut() {
    showToast({ text: 'There is no server to sign out from yet.' })
  }
</script>

<header>
  {#if isPhone.current}
    <PhoneMenu {cluster} {me} onSignOut={signOut} />
    <span class="wordmark">minidns.</span>
  {:else}
    <div class="search"><Search placeholder="Check a name, or find a client or group" /></div>
  {/if}
  <div class="controls">
    <StatusPanel {cluster} {me} {status} {brokenLists} />
    {#if !isPhone.current}
      <Button
        look="borderless"
        icon={otherTheme === 'dark' ? 'moon' : 'sun'}
        aria-label="Switch to the {otherTheme} theme"
        onclick={switchTheme}
      />
      <Menu
        look="borderless"
        items={[
          { text: 'Change password', icon: 'key-round', href: '/settings/password' },
          { text: 'API reference', icon: 'braces', href: '/api-reference' },
          { text: 'Sign out', icon: 'log-out', onChoose: signOut },
        ]}
      >
        {me.name}<span class="caption">{me.role}</span>
      </Menu>
    {/if}
  </div>
</header>

<style>
  header {
    display: flex;
    /* Large text needs a second line. */
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    min-height: 3.25rem;
    /* The words of the last button end where the page ends, or nearly. */
    padding: 0 calc(var(--page-edge) - 12px) 0 var(--page-edge);
  }

  .search {
    flex: 1 1 80px;
    min-width: 0;
    max-width: 360px;
    border-radius: var(--radius-control);
    background: var(--page);
  }

  .controls {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
    margin-left: auto;
  }

  /* Quieter than the buttons of a page, also on a phone. */
  .controls > :global(button) {
    font-size: 0.875rem;
  }

  .wordmark {
    font: 700 var(--type-section-title) var(--font-names);
    letter-spacing: -0.01em;
  }

  @media (width < 768px) {
    header {
      gap: 4px;
      padding: 0 8px 0 4px;
    }
  }
</style>
