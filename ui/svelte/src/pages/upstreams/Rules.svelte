<!-- The second tab: the routing rules in the order in which they are considered. -->
<script lang="ts">
  import type { RoutingRule, Upstreams } from '../../api/upstreams'
  import { nameClients } from '../../dns/upstreams'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import type { Action } from '../../ui/types'

  // The action adds a rule.
  let { upstreams, action }: { upstreams?: Upstreams; action?: Action } = $props()

  const columns: Column<RoutingRule>[] = [
    { title: 'Names', cell: names, width: 42, phone: 'title' },
    { title: 'Asked by', cell: clients, width: 30, phone: 'second', opened: overrides },
    { title: 'Go to the group', cell: group, phone: 'third' },
  ]

  // The last one is the default.
  const rows = $derived<RoutingRule[] | undefined>(
    upstreams && [
      ...upstreams.rules,
      { id: 'default', domain: '', clients: [], groupId: upstreams.defaultId, overrides: [] },
    ],
  )

  function nameGroup(id: string) {
    return upstreams!.groups.find((group) => group.id === id)!.name
  }
</script>

{#snippet names({ id, domain }: RoutingRule)}
  {#if domain}<code>{domain}</code> and below{:else if id === 'default'}Any other name{:else}Any name{/if}
{/snippet}
{#snippet clients({ clients, overrides }: RoutingRule)}
  {#if overrides.length > 0}
    <Status kind="warn" isMarkLast>
      <span class="only-phone">Asked by everyone</span><span class="only-wide">Everyone</span>, even
      {overrides.map((override) => override.clients).join(', ')}
    </Status>
  {:else if clients.length > 0}<span class="only-phone">Asked by</span> {nameClients(clients)}
  {:else}<span class="only-phone">Asked by everyone</span><span class="only-wide">Everyone</span>{/if}
{/snippet}
{#snippet group({ groupId }: RoutingRule)}
  <span class="only-phone">Go to</span>
  {nameGroup(groupId)}
{/snippet}
{#snippet overrides({ domain, groupId, overrides }: RoutingRule)}
  {#each overrides as override (override.clients)}
    <p class="small secondary">
      {override.clients} who ask for a name in <code>{domain}</code> get it from {nameGroup(groupId)}, not from
      {override.group}.
    </p>
  {/each}
{/snippet}

{#if upstreams?.rules.length === 0}
  <EmptyState title="Every name goes to the group {nameGroup(upstreams.defaultId)}." {action}>
    A rule sends some names, or everything that some clients ask for, to another group: work names to the office
    resolver, or the children’s devices to a resolver that filters.
  </EmptyState>
{:else}
  <div class="related">
    <p class="secondary">
      The rule with the longest domain decides. For the same domain, a rule for some clients comes before a rule for
      everyone. That is why rules cannot be moved.
    </p>
    <Table
      label="Routing rules"
      {columns}
      {rows}
      getKey={(rule) => rule.id}
      detailHref={(rule) => `/upstreams/rules/${rule.id}`}
      canOpen={(rule) => rule.overrides.length > 0}
    />
  </div>
{/if}

<style>
  p {
    max-width: 640px;
  }
</style>
