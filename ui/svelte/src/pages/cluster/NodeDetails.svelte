<!-- How the cluster works inside, for someone who looks for a fault in it. -->
<script lang="ts">
  import { getByWeight, type Cluster, type ClusterNode } from '../../api/cluster'
  import type { Merge } from '../../api/conflicts'
  import { formatAge, formatNames } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  let { cluster, isRoot, merge }: { cluster: Cluster; isRoot: boolean; merge?: Merge | null } = $props()

  const count = $derived(cluster.nodes.length)
  const answering = $derived(cluster.nodes.filter((node) => node.silentMinutes === undefined))
  const links = $derived((count * (count - 1)) / 2)
  // A node that is silent has no link to any other.
  const linksUp = $derived((answering.length * (answering.length - 1)) / 2)
  const linkText = $derived(linksUp === links ? `All ${links} links are up.` : `${linksUp} of ${links} links are up.`)
  const weights = $derived(getByWeight(cluster.nodes).map(({ weight }) => String(weight)))
  const reference = $derived(cluster.nodes.find((node) => node.name === cluster.primary) ?? answering[0])

  const columns: Column<ClusterNode>[] = [
    { title: 'Node', kind: 'name', text: ({ name }) => name, width: 13, phone: 'title' },
    { title: 'Weight', kind: 'number', cell: weight, width: 9, phone: 'title-end' },
    { title: 'Link', text: describeLink, width: 42, phone: 'second' },
    { title: 'Term', kind: 'number', text: ({ term }) => String(term), width: 9, phone: 'more' },
    { title: 'Settings, as a hash', cell: hash, phone: 'more' },
  ]

  function describeLink({ name, silentMinutes }: ClusterNode) {
    if (name === cluster.primary) return 'This is the primary'
    if (silentMinutes === undefined) return cluster.primary ? `Direct to ${cluster.primary}` : 'Up'
    const others = answering.filter((node) => node.name !== cluster.primary).map((node) => node.name)
    return others.length > 0 ? `Down. Not reached through ${formatNames(others)} either` : 'Down'
  }
</script>

{#snippet weight(node: ClusterNode)}<span class="only-phone">Weight&nbsp;</span>{node.weight}{/snippet}
{#snippet hash({ name, settingsHash, term }: ClusterNode)}
  <code>{settingsHash}</code>
  {#if name !== reference.name}
    <span class="small secondary">
      {#if settingsHash === reference.settingsHash}the same{:else if term < reference.term}older{:else}different{/if}
    </span>
  {/if}
{/snippet}

<Disclosure title="Advanced" summary="Weights {formatNames(weights)}. {linkText}">
  <div class="related">
    <Table label="How the nodes are connected" {columns} rows={cluster.nodes} getKey={({ name }) => name} />
    <div class="lines notes small secondary">
      <p>
        Of the nodes that are able, the one with the highest weight is the primary.
        {#if isRoot}Open a node and choose “Prefer this node as primary” to have the weights set for you.{/if}
      </p>
      {#if merge}
        <p>
          {formatNames(merge.nodes)} lost contact {formatAge(merge.at)}.
          {merge.items.length > 0 ? 'Some changes wait for a choice.' : 'Their changes were merged automatically.'}
          <a href="/cluster/conflicts">Open the report</a>
        </p>
      {/if}
    </div>
    {#if isRoot}<div><Button href="/cluster/weights">Change weights</Button></div>{/if}
  </div>
</Disclosure>

<style>
  .notes {
    max-width: 640px;
    text-wrap: pretty;
  }
</style>
