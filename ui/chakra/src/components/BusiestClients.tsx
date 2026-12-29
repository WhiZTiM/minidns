import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Table } from '@chakra-ui/react/table'
import { formatCount } from '../format'
import type { Client } from '../mock'
import { useIsPhone } from '../useIsPhone'
import { InertLink } from './InertLink'
import { RankingTitle } from './RankingTitle'

export function BusiestClients({ clients }: { clients: Client[] }) {
  const isPhone = useIsPhone()
  return (
    <section>
      <RankingTitle title="Busiest clients" link="All clients" />
      {isPhone ? <ClientRows clients={clients} /> : <ClientTable clients={clients} />}
    </section>
  )
}

function ClientTable({ clients }: { clients: Client[] }) {
  return (
    <Table.Root aria-label="Busiest clients">
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeader width="46%">Client</Table.ColumnHeader>
          <Table.ColumnHeader width="34%">Address</Table.ColumnHeader>
          <Table.ColumnHeader width="20%" textAlign="end">
            Queries
          </Table.ColumnHeader>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {clients.map((client) => (
          <Table.Row key={client.address}>
            <Table.Cell as="th" scope="row">
              <InertLink variant="plain">{client.name}</InertLink>
            </Table.Cell>
            <Table.Cell textStyle="name" color="ink2">
              {client.address}
            </Table.Cell>
            <Table.Cell textAlign="end">
              <Queries count={client.queries} />
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  )
}

function ClientRows({ clients }: { clients: Client[] }) {
  return (
    <Box as="ul" borderTop="1px solid" borderColor="line2">
      {clients.map((client) => (
        <Box as="li" key={client.address} py="8px" borderBottom="1px solid" borderColor="line">
          <Flex justify="space-between" gap="12px" lineHeight="22px">
            <InertLink variant="plain">{client.name}</InertLink>
            <Queries count={client.queries} />
          </Flex>
          <Box fontFamily="mono" textStyle="small" color="ink2">
            {client.address}
          </Box>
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
