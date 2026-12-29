import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Span } from '@chakra-ui/react/span'
import { Table } from '@chakra-ui/react/table'
import { formatCount } from '../format'
import type { BlockedName } from '../mock'
import { useIsPhone } from '../useIsPhone'
import { InertLink } from './InertLink'
import { RankingTitle } from './RankingTitle'
import { WhyButton } from './WhyButton'

interface BlockedNamesProps {
  names: BlockedName[]
  onAskWhy: (name: string) => void
}

export function BlockedNames(props: BlockedNamesProps) {
  const isPhone = useIsPhone()
  return (
    <section>
      <RankingTitle title="Most blocked names" link="All blocked queries" />
      {isPhone ? <NameRows {...props} /> : <NameTable {...props} />}
    </section>
  )
}

function NameTable({ names, onAskWhy }: BlockedNamesProps) {
  return (
    <Table.Root aria-label="Most blocked names">
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeader width="46%">Name</Table.ColumnHeader>
          <Table.ColumnHeader width="24%">Blocked by list</Table.ColumnHeader>
          <Table.ColumnHeader width="16%" textAlign="end">
            Queries
          </Table.ColumnHeader>
          <Table.ColumnHeader width="14%" />
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {names.map((blocked) => (
          <Table.Row key={blocked.name}>
            <Table.Cell as="th" scope="row" textStyle="name">
              {blocked.name}
            </Table.Cell>
            <Table.Cell color="ink2">{blocked.list}</Table.Cell>
            <Table.Cell textAlign="end">
              <Queries count={blocked.queries} />
            </Table.Cell>
            <Table.Cell textAlign="end">
              <WhyButton name={blocked.name} onAsk={onAskWhy} />
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  )
}

function NameRows({ names, onAskWhy }: BlockedNamesProps) {
  return (
    <Box as="ul" borderTop="1px solid" borderColor="line2">
      {names.map((blocked) => (
        <Box as="li" key={blocked.name} py="6px" borderBottom="1px solid" borderColor="line">
          <Flex justify="space-between" gap="12px" lineHeight="22px">
            <Span fontFamily="mono" overflowWrap="anywhere">
              {blocked.name}
            </Span>
            <Queries count={blocked.queries} />
          </Flex>
          <Flex justify="space-between" align="center" gap="12px" fontSize="13px" color="ink2">
            <span>List: {blocked.list}</span>
            <WhyButton name={blocked.name} onAsk={onAskWhy} height="32px" pl="16px" />
          </Flex>
        </Box>
      ))}
    </Box>
  )
}

function Queries({ count }: { count: number }) {
  return (
    <InertLink variant="plain" fontVariantNumeric="tabular-nums">
      {formatCount(count)}
    </InertLink>
  )
}
