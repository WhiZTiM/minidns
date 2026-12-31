import { canBePrimary, getByWeight, type Cluster, type ClusterNode } from '../../api/cluster'
import { formatMinutes } from '../../format'
import type { MarkKind } from '../../ui/Mark.svelte'

// findNext says which node takes over when the primary fails.
export function findNext({ nodes, primary }: Cluster) {
  return getByWeight(nodes).find((node) => node.name !== primary && canBePrimary(node))
}

export function describeFailover(cluster: Cluster): { kind?: MarkKind; title: string; sentence: string } {
  const { nodes, primary } = cluster
  if (!primary) {
    return {
      kind: 'warn',
      title: 'The cluster is choosing a primary.',
      sentence: 'The primary takes every change and passes it to the others. DNS is answered meanwhile.',
    }
  }
  if (nodes.length === 1) {
    return {
      title: `${primary} answers DNS by itself.`,
      sentence: 'Add a second machine so that DNS keeps working if this one stops.',
    }
  }
  const next = findNext(cluster)
  const others = nodes.filter((node) => !canBePrimary(node)).map((node) => ` ${describePassedOver(node, next)}`)
  const sentence = `${primary} is the primary: it takes every change and passes it to the others.${others.join('')}`
  if (!next) return { kind: 'warn', title: `If ${primary} fails, no node can take over.`, sentence }
  return { title: `If ${primary} fails, ${next.name} takes over.`, sentence }
}

function describePassedOver({ name, weight, silentMinutes }: ClusterNode, next?: ClusterNode) {
  if (silentMinutes !== undefined) {
    return `${name} has not answered for ${formatMinutes(silentMinutes)}, so it could not take over now.`
  }
  const wouldBe = !next || weight > next.weight ? 'would come next' : 'could take over'
  return `${name} ${wouldBe}, but it is passed over while it runs on its last working settings.`
}

export function describeChance(node: ClusterNode, cluster: Cluster) {
  if (node.name === cluster.primary) return 'It is the primary'
  if (node.silentMinutes !== undefined) return 'No. It cannot be reached'
  if (node.setBack) return 'No. A change stopped DNS here'
  return node === findNext(cluster) ? 'Yes, it is next' : 'Yes, after the others'
}
