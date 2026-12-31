<script lang="ts">
  import ClientPicker from '../src/dns/ClientPicker.svelte'
  import type { Client } from '../src/dns/clients'
  import Button from '../src/ui/Button.svelte'
  import Dialog from '../src/ui/Dialog.svelte'
  import Drawer from '../src/ui/Drawer.svelte'
  import Form from '../src/ui/Form.svelte'
  import Select from '../src/ui/Select.svelte'
  import { showToast } from '../src/ui/showToast.svelte'
  import TextField from '../src/ui/TextField.svelte'
  import { known } from './data'
  import Specimen from './Specimen.svelte'

  let shown = $state<'drawer' | 'wide' | 'delete' | 'in use' | 'typed' | 'refused'>()
  let isDeleting = $state(false)
  let isListThere = $state(true)

  let name = $state('TV telemetry')
  let group = $state('default')
  let clients = $state<Client[]>([{ kind: 'group', id: 'tvs', name: 'TVs' }])

  function close() {
    shown = undefined
    isDeleting = false
  }

  function deleteList() {
    close()
    isListThere = false
  }

  function turnOff() {
    showToast({ text: 'The list Ads is off.', onUndo: () => showToast({ text: 'The list Ads is on.' }) })
  }
</script>

<Specimen title="Drawer">
  <div class="row">
    {#if isListThere}<Button onclick={() => (shown = 'drawer')}>Open the list</Button>{/if}
    <Button onclick={() => (shown = 'wide')}>Wide, without a form</Button>
  </div>
</Specimen>

<Specimen title="Dialog">
  <div class="row">
    <Button onclick={() => (shown = 'delete')}>Delete</Button>
    <Button onclick={() => (shown = 'in use')}>In use</Button>
    <Button onclick={() => (shown = 'typed')}>Type the name</Button>
    <Button onclick={() => (shown = 'refused')}>Refused</Button>
  </div>
</Specimen>

<Specimen title="Toasts">
  <div class="row">
    <Button onclick={turnOff}>
      With “Undo”
    </Button>
    <Button onclick={() => showToast({ text: 'Copied.' })}>For 8 seconds</Button>
  </div>
</Specimen>

{#if shown === 'drawer'}
  <Drawer kicker="Blocklist" title="TV telemetry" hasChanges={name !== 'TV telemetry'} onClose={close}>
    <dl class="facts">
      <div><dt>Address</dt><dd><code>https://lists.example.org/tv.txt</code></dd></div>
      <div><dt>Next update</dt><dd>In 21 hours</dd></div>
    </dl>
    <Form
      submitText="Save"
      save={name === 'TV telemetry' ? undefined : { kind: 'changed' }}
      onSubmit={close}
      onCancel={close}
      other={{ text: 'Delete list', kind: 'danger', onChoose: () => (isDeleting = true) }}
    >
      <TextField label="Name" bind:value={name} />
      <Select
        label="Upstream group"
        bind:value={group}
        options={[
          { value: 'default', text: 'Default', detail: '2 resolvers' },
          { value: 'family', text: 'Family filter', detail: '1 resolver' },
        ]}
      />
      <ClientPicker label="Clients" bind:clients {known} canMakeGroup hint="At least one." />
    </Form>
  </Drawer>
{/if}

{#snippet lastRow()}
  <Button onclick={close}>Revoke token</Button>
  <Button onclick={close}>Close</Button>
{/snippet}
{#if shown === 'wide'}
  <Drawer kicker="Token" title="home automation" isWide onClose={close} {lastRow}>
    <dl class="facts"><div><dt>Expires</dt><dd>Never</dd></div></dl>
  </Drawer>
{/if}

{#if isDeleting}
  <Dialog
    title="Delete TV telemetry?"
    action={{ text: 'Delete list', kind: 'danger', onChoose: deleteList }}
    onCancel={() => (isDeleting = false)}
  >
    <p>Its names are no longer blocked.</p>
  </Dialog>
{/if}

{#if shown === 'delete'}
  <Dialog
    title="Delete printer.home.example.com?"
    action={{ text: 'Delete name', kind: 'danger', onChoose: close }}
    onCancel={close}
  >
    <p>Devices that ask for this name will be told that it does not exist.</p>
  </Dialog>
{:else if shown === 'in use'}
  <Dialog title="The group Kids is in use" kind="warn" cancelText="Close" onCancel={close}>
    <p>Change or delete these 2 first. Then the group can be deleted.</p>
    <ul class="rows">
      <li>Routing rule <a href="#rule">Kids to Family filter</a></li>
      <li>Blocklist <a href="#list">Social media</a>, applies only to Kids</li>
    </ul>
  </Dialog>
{:else if shown === 'typed'}
  <Dialog
    title="Remove nas-1 from the cluster?"
    nameToType="nas-1"
    action={{ text: 'Remove node', kind: 'danger', onChoose: close }}
    onCancel={close}
  >
    <p>nas-1 stops answering for this cluster and loses its copy of the settings.</p>
  </Dialog>
{:else if shown === 'refused'}
  <Dialog
    title="Delete printer.home.example.com?"
    action={{ text: 'Delete name', kind: 'danger', disabled: 'The cluster is choosing a primary.', onChoose: close }}
    error="Not deleted: pi-1 did not answer."
    onCancel={close}
  />
{/if}
