<!-- The common settings in groups, or every setting by its key. A person below admin has only a password here. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getSettings } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import KeyTable from './KeyTable.svelte'
  import { closeSetting, getOpenKey } from './openSetting'
  import PasswordDrawer from './PasswordDrawer.svelte'
  import SettingDrawer from './SettingDrawer.svelte'
  import SettingTable from './SettingTable.svelte'

  const passwordHref = '/settings/password'

  const frame = getFrame()
  const settings = load(getSettings)

  const isAllowed = $derived(isAtLeast(frame.me, 'admin'))
  const openKey = $derived(isAllowed ? getOpenKey() : undefined)
  const openSetting = $derived(settings.data?.find(({ key }) => key === openKey))
</script>

<Page
  title="Settings"
  description="How minidns behaves. Every value says where it comes from."
  tabs={isAllowed
    ? [
        { text: 'Settings', href: '/settings' },
        { text: 'All settings, by key', href: '/settings/keys', count: settings.data?.length },
      ]
    : []}
  currentHref={route.path === '/settings/keys' ? route.path : '/settings'}
  otherActions={isAllowed ? [{ text: 'Users and tokens', href: '/settings/users' }] : []}
>
  {#if !isAllowed}
    <EmptyState
      title="Only admins and root can see the settings."
      action={{ text: 'Change your password', href: passwordHref }}
    />
  {:else if settings.error}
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
    <KeyTable settings={settings.data} />
  {:else}
    <SettingTable settings={settings.data} />
  {/if}
</Page>

{#if route.path === passwordHref}
  <PasswordDrawer onClose={() => closeTo('/settings')} />
{:else if openSetting}
  {#key openSetting.key}
    <SettingDrawer
      setting={openSetting}
      typedValue={route.query.get('value') ?? undefined}
      onSaved={settings.reload}
      onClose={closeSetting}
    />
  {/key}
{:else if openKey && settings.data}
  <Drawer title="There is no such setting" onClose={closeSetting}>
    <EmptyState title="The address is wrong, or this version has no setting with that key." />
  </Drawer>
{/if}
