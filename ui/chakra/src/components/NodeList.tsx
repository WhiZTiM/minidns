import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Span } from '@chakra-ui/react/span'
import { Table } from '@chakra-ui/react/table'
import { formatCount, formatMinutes } from '../format'
import type { ClusterNode, Range } from '../mock'
import { minutesSinceAnswer } from '../mockRedesign'
import { useIsPhone } from '../useIsPhone'
import { InertLink } from './InertLink'
import { Mark } from './Mark'

interface NodeListProps {
  nodes: ClusterNode[]
  range: Range
}

export function NodeList({ nodes, range }: NodeListProps) {
  return useIsPhone() ? <NodeRows nodes={nodes} /> : <NodeTable nodes={nodes} range={range} />
}

function NodeTable({ nodes, range }: NodeListProps) {
  return (
    <Table.Root aria-label="Nodes">
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeader width="24%">Node</Table.ColumnHeader>
          <Table.ColumnHeader width="18%">Role</Table.ColumnHeader>
          <Table.ColumnHeader width="38%">State</Table.ColumnHeader>
          <Table.ColumnHeader width="20%" textAlign="end">
            Queries, {range === '24h' ? '24 h' : '7 d'}
          </Table.ColumnHeader>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {nodes.map((node) => (
          <Table.Row key={node.name}>
            <Table.Cell as="th" scope="row">
              <Flex align="center" gap="8px">
                <Mark kind={node.queries === null ? 'bad' : 'ok'} />
                <InertLink variant="plain" textStyle="name">
                  {node.name}
                </InertLink>
              </Flex>
            </Table.Cell>
            <Table.Cell color="ink2">{node.role}</Table.Cell>
            <Table.Cell fontWeight={node.queries === null ? '600' : undefined}>{describeState(node)}</Table.Cell>
            <Table.Cell textAlign="end">
              <Queries node={node} />
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  )
}

function NodeRows({ nodes }: { nodes: ClusterNode[] }) {
  return (
    <div>
      <chakra.h2 mb="4px" textStyle="smallHeading" color="ink3">
        Nodes
      </chakra.h2>
      <ul>
        {nodes.map((node) => (
          <Box as="li" key={node.name} py="8px" borderBottom="1px solid" borderColor="line">
            <Flex align="center" justify="space-between" gap="12px">
              <Flex align="center" gap="8px">
                <Mark kind={node.queries === null ? 'bad' : 'ok'} />
                <InertLink variant="plain" textStyle="name" fontSize="14px">
                  {node.name}
                </InertLink>
                <Span fontSize="13px" color="ink2">
                  {node.role}
                </Span>
              </Flex>
              <Queries node={node} />
            </Flex>
            <Box
              mt="2px"
              pl="18px"
              textStyle="small"
              fontWeight={node.queries === null ? '600' : undefined}
              color={node.queries === null ? 'ink' : 'ink2'}
            >
              {describeState(node)}
            </Box>
          </Box>
        ))}
      </ul>
    </div>
  )
}

function Queries({ node }: { node: ClusterNode }) {
  if (node.queries === null) return <Span color="ink2">Not counted</Span>
  return (
    <InertLink variant="plain" fontVariantNumeric="tabular-nums">
      {formatCount(node.queries)}
    </InertLink>
  )
}

function describeState(node: ClusterNode): string {
  if (node.queries !== null) return 'Answering'
  return `No answer for ${formatMinutes(minutesSinceAnswer[node.name as keyof typeof minutesSinceAnswer])}`
}
