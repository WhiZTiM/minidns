<script lang="ts">
  import type { Cluster } from '../api/cluster'
  import type { Me } from '../api/session'
  import { describeServer } from '../summary'
  import { getOtherTheme, switchTheme } from '../theme.svelte'
  import Button from '../ui/Button.svelte'
  import Modal from '../ui/Modal.svelte'
  import Navigation from './Navigation.svelte'

  let { cluster, me, onSignOut }: { cluster: Cluster; me: Me; onSignOut: () => void } = $props()

  const id = $props.id()
  let isOpen = $state(false)

  const otherTheme = $derived(getOtherTheme())

  function close() {
    isOpen = false
  }
</script>

<span class="large-icon">
  <Button look="borderless" icon="menu" aria-label="Menu" aria-expanded={isOpen} onclick={() => (isOpen = true)} />
</span>
{#if isOpen}
  <Modal place="screen" titleId={id} onClose={close}>
    <header>
      <span class="large-icon"><Button look="borderless" icon="close" aria-label="Close" onclick={close} /></span>
      <span class="wordmark">minidns.</span>
      <h2 {id} class="visually-hidden">Menu</h2>
    </header>
    <div class="pages"><Navigation onChoose={close} /></div>
    <footer>
      <Button look="borderless" icon={otherTheme === 'dark' ? 'moon' : 'sun'} onclick={switchTheme}>
        Switch to the {otherTheme} theme
      </Button>
      <div class="account">
        <span>{me.name} <span class="secondary">{me.role}</span></span>
        <Button look="link" onclick={onSignOut}>Sign out</Button>
      </div>
      <a href="/settings/password" onclick={close}>Change password</a>
      <a href="/api-reference" onclick={close}>API reference</a>
      <p class="caption">{describeServer(cluster).join(' ')}</p>
    </footer>
  </Modal>
{/if}

<style>
  .large-icon :global(svg) {
    width: 20px;
    height: 20px;
  }

  /* As in the top bar, so that the menu seems to open under it. */
  header {
    flex: none;
    display: flex;
    align-items: center;
    gap: 4px;
    box-sizing: content-box;
    height: 3.25rem;
    padding: 0 8px 0 4px;
    border-bottom: 1px solid var(--line);
  }

  .wordmark {
    font: 700 var(--type-section-title) var(--font-names);
    letter-spacing: -0.01em;
  }

  .pages {
    padding: 12px 8px 24px;
  }

  footer {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    margin-top: auto;
    padding: 8px 20px 16px;
    border-top: 1px solid var(--line);
  }

  /* Its icon lines up with the text. */
  footer > :global(button) {
    margin-left: -10px;
  }

  .account {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    height: var(--control-height);
    font: 400 var(--type-control) var(--font-text);
  }

  .caption {
    margin-top: 4px;
    font-size: 0.75rem;
    line-height: 1.125rem;
  }
</style>
