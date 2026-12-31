<!-- The common settings in groups, or every setting by its key. A person below admin has only a password here. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getSettings } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import KeyTable from './KeyTable.svelte'
  import PasswordPage from './PasswordPage.svelte'
  import SettingTable from './SettingTable.svelte'

  const frame = getFrame()
  const settings = load(getSettings)
</script>

{#if !isAtLeast(frame.me, 'admin')}
  <PasswordPage />
{:else}
  <Page
    title="Settings"
    description="How minidns behaves. Every value says where it comes from."
    tabs={[
      { text: 'Settings', href: '/settings' },
      { text: 'All settings, by key', href: '/settings/keys', count: settings.data?.length },
    ]}
    currentHref={route.path}
    otherActions={[{ text: 'Users and tokens', href: '/settings/users' }]}
  >
    {#if settings.error}
      <EmptyState
        kind="failed"
        title="The settings could not be loaded."
        action={{ text: 'Retry', onChoose: settings.reload }}
      >
        {settings.error.message}
      </EmptyState>
    {:else if !settings.data}
      <LoadingRows waitingFor="the primary" />
    {:else if route.path === '/settings/keys'}
      <KeyTable settings={settings.data} onSaved={settings.reload} />
    {:else}
      <SettingTable settings={settings.data} onSaved={settings.reload} />
    {/if}
  </Page>
{/if}
