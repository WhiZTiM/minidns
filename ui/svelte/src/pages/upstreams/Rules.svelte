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
    { title: 'Asked by', cell: clients, width: 25, phone: 'second' },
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

{#snippet names({ domain }: RoutingRule)}
  {#if domain}<code>{domain}</code> and the names below it{:else}Any name{/if}
{/snippet}
{#snippet clients({ clients }: RoutingRule)}
  <span class="only-phone">Asked by</span>
  {#if clients.length > 0}{nameClients(clients)}
  {:else}<span class="only-phone">everyone</span><span class="only-wide">Everyone</span>{/if}
{/snippet}
{#snippet group({ id, groupId }: RoutingRule)}
  <span class="only-phone">Go to</span>
  {nameGroup(groupId)}
  {#if id === 'default'}<span class="small secondary">when no rule above fits</span>{/if}
{/snippet}
{#snippet overrides({ domain, groupId, overrides }: RoutingRule)}
  <div class="small">
    {#each overrides as override (override.clients)}
      <Status kind="warn">
        {override.clients} who ask for a name in <code>{domain}</code> get it from {nameGroup(groupId)}, not from
        {override.group}.
      </Status>
    {/each}
  </div>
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
      hasBelow={(rule) => rule.overrides.length > 0}
      below={overrides}
    />
  </div>
{/if}

<style>
  p {
    max-width: 640px;
  }
</style>
