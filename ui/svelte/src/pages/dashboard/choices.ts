import type { NodeName, Range } from '../../api/stats'

export const ranges: Record<Range, string> = { '24h': 'Last 24 hours', '7d': 'Last 7 days' }

// The example data has numbers for these nodes only.
export const nodeNames: Record<NodeName, string> = { all: 'All nodes', 'pi-1': 'pi-1', 'pi-2': 'pi-2' }
