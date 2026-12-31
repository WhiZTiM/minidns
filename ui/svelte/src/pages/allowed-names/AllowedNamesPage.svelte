<script lang="ts">
  import { ApiError } from '../../api/api'
  import { addFilter, getFilters, removeFilter, type Filter } from '../../api/filters'
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { formatAge, formatCount } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route, setQuery, withQuery } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import TextField from '../../ui/TextField.svelte'
  import AddNameDrawer from './AddNameDrawer.svelte'

  // The second tab, or the drawer over a tab that adds a name.
  let { part }: { part?: 'blocked' | 'allow' | 'block' } = $props()

  const columns: Column<Filter>[] = [
    { title: 'Name', cell: name, width: 25, phone: 'title' },
    { title: 'Covers', text: describeCover, width: 22, phone: 'second' },
    { title: 'For', cell: clients, width: 11, phone: 'third' },
    { title: 'Added', text: describeAdding, width: 20, phone: 'more' },
    { title: 'Asked, 24 h', kind: 'number', cell: queries, width: 12, phone: 'title-end' },
    { title: 'Remove', kind: 'action', cell: remove },
  ]
  const allowing = {
    action: 'allow' as const,
    href: '/allowed-names',
    label: 'Allowed names',
    note: 'These names are answered even when a blocklist contains them.',
    add: { text: 'Allow a name', href: '/allowed-names/allow' },
  }
  const blocking = {
    action: 'block' as const,
    href: '/allowed-names/blocked',
    label: 'Blocked names',
    note: 'Devices that ask for these names are told that they do not exist, whether or not a list contains them.',
    add: { text: 'Block a name', href: '/allowed-names/block' },
  }

  const { me } = getFrame()
  const canChange = isAtLeast(me, 'editor')
  const filters = load(getFilters)

  const tab = $derived(part === 'blocked' || part === 'block' ? blocking : allowing)
  const search = $derived(route.query.get('search') ?? '')
  const rows = $derived(find(tab.action))
  const shown = $derived(rows?.filter((filter) => filter.name.includes(search.trim().toLowerCase())))

  function find(action: Filter['action']) {
    return filters.data?.filter((filter) => filter.action === action)
  }

  function describeCover(filter: Filter) {
    return filter.coversSubdomains ? 'And every name below it' : 'Only this name'
  }

  function describeAdding({ addedAt, addedBy }: Filter) {
    const age = formatAge(addedAt)
    return `${age[0].toUpperCase()}${age.slice(1)} by ${addedBy}`
  }

  async function removeName({ id, name, action, coversSubdomains, group }: Filter) {
    if (!(await change(() => removeFilter(id)))) return
    showToast({
      text: `Removed ${name} from the ${action === 'allow' ? 'allowed' : 'blocked'} names.`,
      onUndo: () => change(() => addFilter({ name, action, coversSubdomains, groupId: group?.id })),
    })
  }

  async function finishAdding({ id, name, action, group }: Filter) {
    await filters.reload()
    closeTo(withQuery(tab.href))
    showToast({
      text: `${action === 'allow' ? 'Allowed' : 'Blocked'} ${name} for ${group?.name ?? 'everyone'}.`,
      onUndo: () => change(() => removeFilter(id)),
    })
  }

  // Returns whether it was saved.
  async function change(write: () => Promise<unknown>) {
    try {
      await write()
      await filters.reload()
      return true
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
      return false
    }
  }
</script>

{#snippet name(filter: Filter)}
  <a class="quiet" href="/lookup?name={encodeURIComponent(filter.name)}"><code>{filter.name}</code></a>
{/snippet}
{#snippet clients({ group }: Filter)}
  <span class="only-phone">For</span>
  {#if group}<a class="quiet" href="/client-groups/{group.id}">{group.name}</a>
  {:else}<span class="only-phone">everyone</span><span class="only-wide">Everyone</span>{/if}
{/snippet}
{#snippet queries({ name, queries }: Filter)}
  {#if queries > 0}
    <a class="quiet" href="/query-log?name={encodeURIComponent(name)}">{formatCount(queries)}</a>
  {:else}<span class="caption">None</span>{/if}<span class="only-phone">&nbsp;in 24 h</span>
{/snippet}
{#snippet remove(filter: Filter)}
  <Button look="link" aria-label="Remove {filter.name}" onclick={() => removeName(filter)}>Remove</Button>
{/snippet}

<Page
  title="Allowed and blocked"
  description="Names you decided by hand. They count before any blocklist."
  isReadOnly={!canChange}
  action={canChange && rows?.length !== 0 ? tab.add : undefined}
  tabs={[
    { text: 'Allowed', href: allowing.href, count: find('allow')?.length },
    { text: 'Blocked', href: blocking.href, count: find('block')?.length },
  ]}
  currentHref={tab.href}
>
  {#if filters.error}
    <EmptyState
      kind="failed"
      title="The names could not be loaded."
      action={{ text: 'Retry', onChoose: filters.reload }}
    >
      {filters.error.message}
    </EmptyState>
  {:else if rows?.length === 0 && tab === allowing}
    <EmptyState title="No name is allowed by hand." action={canChange ? tab.add : undefined}>
      When a blocklist stops a site that you need, allow its name here. The quickest way is “Why?” beside the blocked
      query in the <a href="/query-log?result=blocked">query log</a>.
    </EmptyState>
  {:else if rows?.length === 0}
    <EmptyState title="No name is blocked by hand." action={canChange ? tab.add : undefined}>
      Block a single name here. To block many names at once, <a href="/blocklists/add">add a blocklist</a>.
    </EmptyState>
  {:else}
    <div class="related">
      <TextField
        label="Search these names"
        isLabelHidden
        type="search"
        placeholder="Search these names"
        bind:value={() => search, (typed) => setQuery({ search: typed })}
      />
      {#if shown?.length === 0}
        <EmptyState
          kind="filtered"
          title="No name here contains “{search}”."
          action={{ text: 'Clear the search', onChoose: () => setQuery({ search: undefined }) }}
        />
      {:else}
        <p class="small secondary">{tab.note}</p>
        <Table
          label={tab.label}
          columns={canChange ? columns : columns.slice(0, -1)}
          rows={shown}
          getKey={(filter) => filter.id}
        />
      {/if}
    </div>
  {/if}
</Page>

{#if canChange && (part === 'allow' || part === 'block')}
  <AddNameDrawer action={part} onAdded={finishAdding} onClose={() => closeTo(withQuery(tab.href))} />
{/if}
