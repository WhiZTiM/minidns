<!-- A whole page made of the components, to see whether they fit together. It becomes pages/blocklists/. -->
<script lang="ts">
  import ClientPicker from '../src/dns/ClientPicker.svelte'
  import type { Client } from '../src/dns/clients'
  import { formatCount } from '../src/format'
  import Button from '../src/ui/Button.svelte'
  import Checkbox from '../src/ui/Checkbox.svelte'
  import Dialog from '../src/ui/Dialog.svelte'
  import Drawer from '../src/ui/Drawer.svelte'
  import EmptyState from '../src/ui/EmptyState.svelte'
  import Form from '../src/ui/Form.svelte'
  import Page from '../src/ui/Page.svelte'
  import RadioGroup from '../src/ui/RadioGroup.svelte'
  import { showToast } from '../src/ui/showToast.svelte'
  import Status from '../src/ui/Status.svelte'
  import Table, { type Column } from '../src/ui/Table.svelte'
  import TextField from '../src/ui/TextField.svelte'
  import Toasts from '../src/ui/Toasts.svelte'
  import Verdict from '../src/ui/Verdict.svelte'
  import { exampleBlocklists, type Blocklist } from './blocklistData'
  import { known } from './data'

  const columns: Column<Blocklist>[] = [
    { title: 'List', text: (list) => list.name, width: 20, phone: 'title' },
    { title: 'Applies to', cell: whoFor, width: 16, phone: 'third' },
    { title: 'State', cell: listState, width: 40, phone: 'second' },
    { title: 'Names', kind: 'number', cell: nameCount, width: 11, phone: 'title-end' },
    { title: 'Blocked, 24 h', kind: 'number', cell: blockedCount, phone: 'more' },
  ]

  let lists = $state(exampleBlocklists)
  let openId = $state(readOpenId())
  let draft = $state({ name: '', isOn: true, isUpdatedDaily: true, appliesTo: 'everyone', clients: [] as Client[] })
  let isChecked = $state(false)
  let isDeleting = $state(false)

  const openList = $derived(lists.find((list) => list.id === openId))
  const missing = $derived(draft.appliesTo === 'some' && draft.clients.length === 0)
  const hasChanges = $derived(openList !== undefined && JSON.stringify(draft) !== JSON.stringify(makeDraft(openList)))

  $effect(() => {
    if (openList) draft = makeDraft(openList)
    isChecked = false
  })

  function readOpenId() {
    return location.hash.slice('#list-'.length)
  }

  function makeDraft({ name, isOn, isUpdatedDaily, clients }: Blocklist) {
    return { name, isOn, isUpdatedDaily, appliesTo: clients.length > 0 ? 'some' : 'everyone', clients }
  }

  function closeDrawer() {
    location.hash = ''
  }

  function save() {
    isChecked = true
    if (!openList || missing || !draft.name) return
    const before = lists
    const { name, isOn, isUpdatedDaily, appliesTo } = $state.snapshot(draft)
    const clients = appliesTo === 'some' ? $state.snapshot(draft.clients) : []
    const wasTurnedOff = openList.isOn && !isOn
    lists = lists.map((list) => (list === openList ? { ...list, name, isOn, isUpdatedDaily, clients } : list))
    closeDrawer()
    if (!wasTurnedOff) return
    showToast({ text: `Turned off ${name}. Its names are no longer blocked.`, onUndo: () => (lists = before) })
  }

  function deleteList() {
    lists = lists.filter((list) => list !== openList)
    isDeleting = false
    closeDrawer()
  }
</script>

<svelte:window onhashchange={() => (openId = readOpenId())} />

{#snippet nameCount(list: Blocklist)}{formatCount(list.names)}<span class="only-phone">&nbsp;names</span>{/snippet}
{#snippet blockedCount(list: Blocklist)}
  {#if list.isOn}{formatCount(list.blocked)}{:else}<span class="caption">None</span>{/if}
{/snippet}
{#snippet whoFor(list: Blocklist)}
  {#if list.clients.length > 0}
    Only <span class="only-phone">for</span>
    {list.clients.map((client) => client.name).join(', ')}
  {:else}<span class="only-phone">For everyone</span><span class="only-wide">Everyone</span>{/if}
{/snippet}
{#snippet oldAddress()}
  Its address <code>lists.example.org</code> cannot be found. The copy from 9 days ago stays in use.
{/snippet}
{#snippet listState(list: Blocklist)}
  {#if !list.isOn}
    <Status detail="Its names are not blocked."><span class="off">Off</span></Status>
  {:else if list.isOld}
    <div class="lines">
      <Status kind="warn" detail={oldAddress}><strong>{list.updated}</strong></Status>
      <div class="under-words small">
        <Button look="link">Try again</Button>
        <Button look="link" onclick={() => (location.hash = `#list-${list.id}`)}>Change the address</Button>
      </div>
    </div>
  {:else}
    <Status kind="ok">{list.updated}</Status>
  {/if}
{/snippet}
{#snippet footer()}
  <p>
    247,900 different names are blocked. A name on two lists is counted once. Together the lists use 6 MB of memory.
  </p>
  <p>
    Is a list blocking a name that you need? Find the name in the <a href="#query-log">query log</a> and choose “Why?”,
    or add it to the <a href="#allowed-names">allowed names</a>.
  </p>
{/snippet}

<Page
  title="Blocklists"
  description="Names on these lists are not answered."
  action={{ text: 'Add list', href: '#add' }}
  otherActions={[{ text: 'Update all now', onChoose: () => showToast({ text: 'All lists are being updated.' }) }]}
>
  {#if lists.length > 0}
    <div class="stack">
      <Verdict kind="warn" title="3 of 4 lists are up to date.">
        Trackers could not be fetched for 9 days and blocks with the copy it has. A fifth list, Social media, is turned
        off.
      </Verdict>
      <Table
        label="Blocklists"
        {columns}
        rows={lists}
        getKey={(list) => list.id}
        detailHref={(list) => `#list-${list.id}`}
        {footer}
      />
    </div>
  {:else}
    <EmptyState title="Nothing is blocked." action={{ text: 'Choose a list', href: '#add' }}>
      A blocklist is a list of names, such as those of ad servers. minidns does not answer for a name on a list, so the
      ad or tracker does not load.
    </EmptyState>
  {/if}
</Page>
<Toasts />

{#if openList}
  <Drawer kicker="Blocklist" title={openList.name} {hasChanges} onClose={closeDrawer}>
    <div class="lines">
      {#if openList.isOn && !openList.isOld}<Status kind="ok">Up to date. {openList.updated}.</Status>
      {:else}{@render listState(openList)}{/if}
      <dl class="facts">
        <div><dt>Address</dt><dd><code>{openList.address}</code></dd></div>
        <div>
          <dt>Names</dt>
          <dd>{formatCount(openList.names)}, of which {formatCount(openList.sharedNames)} are on other lists too</dd>
        </div>
        <div>
          <dt>Blocked</dt>
          <dd><a href="#query-log">{formatCount(openList.blocked)} queries</a> in the last 24 hours</dd>
        </div>
        <div><dt>Next update</dt><dd>In 21 hours</dd></div>
      </dl>
      <div class="update"><Button>Update now</Button></div>
    </div>
    <Form
      submitText="Save"
      save={isChecked && (missing || !draft.name) ? { kind: 'refused' } : hasChanges ? { kind: 'changed' } : undefined}
      onSubmit={save}
      onCancel={closeDrawer}
      other={{ text: 'Delete list', onChoose: () => (isDeleting = true) }}
    >
      <TextField
        label="Name"
        bind:value={draft.name}
        error={isChecked && !draft.name ? 'Give the list a name.' : undefined}
      />
      <RadioGroup
        label="Applies to"
        bind:value={draft.appliesTo}
        options={[
          { value: 'everyone', text: 'Everyone' },
          { value: 'some', text: 'Only some clients' },
        ]}
      />
      {#if draft.appliesTo === 'some'}
        <ClientPicker
          label="Clients"
          bind:clients={draft.clients}
          {known}
          canMakeGroup
          hint="At least one. To apply the list to no one, turn it off below."
          error={isChecked && missing ? 'Add at least one client.' : undefined}
        />
      {/if}
      <div>
        <Checkbox
          label="Update this list every day"
          bind:checked={draft.isUpdatedDaily}
          hint="Otherwise only when you choose “Update now”."
        />
        <Checkbox
          label="Use this list"
          bind:checked={draft.isOn}
          hint="When this is off, its names are no longer blocked. The list is kept."
        />
      </div>
    </Form>
  </Drawer>
{/if}

{#if isDeleting && openList}
  <Dialog
    title="Delete {openList.name}?"
    action={{ text: 'Delete list', onChoose: deleteList }}
    onCancel={() => (isDeleting = false)}
  >
    <p>Its {formatCount(openList.names)} names are no longer blocked, unless another list has them.</p>
  </Dialog>
{/if}

<style>
  /* Under the words of the state, not under its mark. */
  .under-words {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
    padding-left: 18px;
  }

  /* Also dark on a phone, where the state of a list is grey. */
  .off {
    color: var(--text);
  }

  .update {
    margin-top: 4px;
  }

  @media (width < 768px) {
    .under-words {
      margin-bottom: 6px;
    }
  }
</style>
