<script lang="ts">
  import { ApiError } from '../../api/api'
  import { getBlocklists, refreshBlocklist, updateBlocklist, type Blocklist } from '../../api/blocklists'
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { formatCount } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import BlocklistDrawer from './BlocklistDrawer.svelte'
  import BlocklistProblem from './BlocklistProblem.svelte'
  import BlocklistState from './BlocklistState.svelte'
  import { describeClients, describeForClients, hasProblem, summarizeLists } from './describe'
  import FetchDrawer from './FetchDrawer.svelte'

  // The list whose drawer is open.
  let { id }: { id?: string } = $props()

  const columns: Column<Blocklist>[] = [
    { title: 'List', cell: listName, width: 20, phone: 'title' },
    { title: 'Applies to', cell: clients, width: 17, phone: 'third' },
    { title: 'State', cell: listState, width: 34, phone: 'second', opened: problem },
    { title: 'Names', kind: 'number', cell: nameCount, width: 14, phone: 'title-end' },
    { title: 'Blocked, 24 h', kind: 'number', cell: blockedCount, phone: 'more' },
  ]

  const { me } = getFrame()
  const canChange = isAtLeast(me, 'editor')
  const blocklists = load(getBlocklists)

  const lists = $derived(blocklists.data?.lists)
  const hasActions = $derived(canChange && lists?.length !== 0)
  const openList = $derived(lists?.find((list) => list.id === id))
  const isAdding = $derived(canChange && route.path === '/blocklists/add')
  const listsInUse = $derived(lists?.filter((list) => list.isOn) ?? [])
  const upToDate = $derived(listsInUse.filter((list) => !list.fetching && !list.problem))
  const verdict = $derived.by(() => {
    if (listsInUse.length === 0) return { kind: 'warn' as const, title: 'Every list is turned off.' }
    if (upToDate.length === listsInUse.length) return { kind: 'ok' as const, title: 'All lists are up to date.' }
    return { kind: 'warn' as const, title: `${upToDate.length} of ${listsInUse.length} lists are up to date.` }
  })

  // To see how far a download is.
  poll(1, () => {
    if (lists?.some((list) => list.fetching)) blocklists.reload()
  })

  function closeDrawer() {
    closeTo('/blocklists')
  }

  function refresh(list: Blocklist, acceptShrink?: boolean) {
    return change(() => refreshBlocklist(list.id, acceptShrink))
  }

  function refreshAll() {
    showToast({ text: 'All lists are being updated.' })
    return change(() => Promise.all(listsInUse.map((list) => refreshBlocklist(list.id))))
  }

  async function finishSaving(before: Blocklist, isOn: boolean) {
    await blocklists.reload()
    closeDrawer()
    if (!before.isOn || isOn) return
    showToast({
      text: `Turned off ${before.name}. Its ${formatCount(before.names)} names are no longer blocked.`,
      onUndo: () => change(() => updateBlocklist(before.id, before)),
    })
  }

  async function finishAdding() {
    await blocklists.reload()
    closeDrawer()
  }

  async function finishDeleting() {
    closeDrawer()
    await blocklists.reload()
  }

  async function change(write: () => Promise<unknown>) {
    try {
      await write()
      await blocklists.reload()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

{#snippet listName(list: Blocklist)}
  {list.name}{#if list.kind === 'allow'}<span class="small secondary">, names to allow</span>{/if}
{/snippet}
{#snippet nameCount(list: Blocklist)}
  {#if list.updatedAt}{formatCount(list.names)}<span class="only-phone">&nbsp;names</span>
  {:else}<span class="caption">Not yet</span>{/if}
{/snippet}
{#snippet blockedCount(list: Blocklist)}
  {#if list.isOn && list.blocked > 0}
    <a class="quiet" href="/query-log?list={encodeURIComponent(list.name)}">{formatCount(list.blocked)}</a>
  {:else}<span class="caption">None</span>{/if}
{/snippet}
{#snippet clients(list: Blocklist)}
  <span class="only-wide">{describeClients(list)}</span><span class="only-phone">{describeForClients(list)}</span>
{/snippet}
{#snippet listState(list: Blocklist)}<BlocklistState {list} />{/snippet}
{#snippet problem(list: Blocklist)}
  <BlocklistProblem {list} onRefresh={canChange ? (acceptShrink) => refresh(list, acceptShrink) : undefined} />
{/snippet}
{#snippet footer()}
  <p>
    {formatCount(blocklists.data!.uniqueNames)} different names are blocked. A name on two lists is counted once.
    Together the lists use {blocklists.data!.memoryMB} MB of memory.
  </p>
  <p>
    Is a list blocking a name that you need? Find the name in the
    <a href="/query-log?result=blocked">query log</a> and choose “Why?”, or add it to the
    <a href="/allowed-names">allowed names</a>.
  </p>
{/snippet}

<Page
  title="Blocklists"
  description="Names on these lists are not answered."
  isReadOnly={!canChange}
  action={hasActions ? { text: 'Add list', href: '/blocklists/add' } : undefined}
  otherActions={hasActions ? [{ text: 'Update all now', onChoose: refreshAll }] : undefined}
>
  {#if blocklists.error}
    <EmptyState
      kind="failed"
      title="The blocklists could not be loaded."
      action={{ text: 'Retry', onChoose: blocklists.reload }}
    >
      {blocklists.error.message}
    </EmptyState>
  {:else if lists?.length === 0}
    <EmptyState
      title="Nothing is blocked."
      action={canChange ? { text: 'Choose a list', href: '/blocklists/add' } : undefined}
    >
      A blocklist is a list of names, such as those of ad servers. minidns does not answer for a name on a list, so the
      ad or tracker does not load.
    </EmptyState>
  {:else}
    <div class="stack">
      {#if lists}<Verdict {...verdict}>{summarizeLists(lists)}</Verdict>{/if}
      <Table
        label="Blocklists"
        {columns}
        rows={lists}
        getKey={(list) => list.id}
        detailHref={(list) => `/blocklists/${list.id}`}
        canOpen={hasProblem}
        footer={lists && footer}
      />
    </div>
  {/if}
</Page>

{#if isAdding}
  <BlocklistDrawer isReadOnly={false} onSaved={finishAdding} onClose={closeDrawer} />
{:else if openList}
  {#key openList.id}
    {#if canChange && openList.fetching && !openList.updatedAt}
      <FetchDrawer list={openList} onDeleted={finishDeleting} onClose={closeDrawer} />
    {:else}
      <BlocklistDrawer
        list={openList}
        isReadOnly={!canChange}
        onRefresh={(acceptShrink) => refresh(openList, acceptShrink)}
        onSaved={(isOn) => finishSaving(openList, isOn)}
        onDeleted={finishDeleting}
        onClose={closeDrawer}
      />
    {/if}
  {/key}
{:else if id && lists}
  <Drawer title="This list is gone" onClose={closeDrawer}>
    <EmptyState title="It was deleted, or the address is wrong." />
  </Drawer>
{/if}
