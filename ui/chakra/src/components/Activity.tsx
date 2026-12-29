import { chakra } from '@chakra-ui/react/styled-system'
import { Flex } from '@chakra-ui/react/flex'
import { formatCount, formatList } from '../format'
import type { ClusterNode, Dashboard, NodeName, Range } from '../mock'
import { getAnswers } from '../mockRedesign'
import { AnswerBar } from './AnswerBar'
import { InertLink } from './InertLink'
import { Mark } from './Mark'
import { QueriesOverTime } from './QueriesOverTime'
import { Select } from './Select'

const ranges: { value: Range; text: string }[] = [
  { value: '24h', text: 'Last 24 hours' },
  { value: '7d', text: 'Last 7 days' },
]
const nodeNames: { value: NodeName; text: string }[] = [
  { value: 'all', text: 'All nodes' },
  { value: 'pi-1', text: 'pi-1' },
  { value: 'pi-2', text: 'pi-2' },
]

interface ActivityProps {
  isFresh: boolean
  dashboard: Dashboard
  nodes: ClusterNode[]
  node: NodeName
  onNodeChange: (node: NodeName) => void
  range: Range
  onRangeChange: (range: Range) => void
}

export function Activity({ isFresh, dashboard, nodes, node, onNodeChange, range, onRangeChange }: ActivityProps) {
  const counted = nodes.filter((n) => n.queries !== null).map((n) => n.name)
  const missing = nodes.filter((n) => n.queries === null).map((n) => n.name)

  return (
    <Flex as="section" aria-label="Activity" direction="column" gap="24px">
      <Flex wrap="wrap" align="center" gap="12px 16px">
        <Flex gap="8px" flex={{ base: '1 1 100%', md: 'none' }}>
          <Select label="Period" value={range} options={ranges} onChange={onRangeChange} fontWeight="600" />
          {!isFresh && <Select label="Nodes" value={node} options={nodeNames} onChange={onNodeChange} />}
        </Flex>
        {node === 'all' && missing.length > 0 && (
          <Flex as="p" align="baseline" gap="8px" textStyle="small" textWrap="pretty">
            <Mark kind="warn" />
            <span>
              These numbers cover {formatList(counted)} only. {formatList(missing)} did not answer.
            </span>
          </Flex>
        )}
      </Flex>
      {!isFresh && (
        <>
          <Flex
            direction={{ base: 'column', lg: 'row' }}
            align={{ base: 'stretch', lg: 'flex-end' }}
            gap={{ base: '24px', lg: '64px' }}
          >
            <div>
              <chakra.p textStyle="figure">
                <InertLink variant="plain">{formatCount(dashboard.queries)}</InertLink>
              </chakra.p>
              <chakra.p color="ink2">
                queries from <InertLink variant="plain">{dashboard.clients} clients</InertLink>
              </chakra.p>
            </div>
            <AnswerBar answers={getAnswers(dashboard)} />
          </Flex>
          <chakra.p mt="-8px" textStyle="small" color="ink2" textWrap="pretty">
            A typical answer takes {dashboard.answerMs} ms, or {dashboard.upstreamMs} ms when minidns has to ask
            upstream. The cache holds {dashboard.cacheUsedMB} of {dashboard.cacheSizeMB} MB.
          </chakra.p>
        </>
      )}
      <QueriesOverTime isEmpty={isFresh} buckets={dashboard.buckets} range={range} />
    </Flex>
  )
}
