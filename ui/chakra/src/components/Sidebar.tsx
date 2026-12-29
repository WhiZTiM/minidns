import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { servedBy, type MockState } from '../mockRedesign'
import { InertLink } from './InertLink'

const groups = [
  { name: 'Activity', pages: ['Query log', 'Lookup'] },
  { name: 'DNS', pages: ['Local DNS', 'Client groups', 'Upstreams'] },
  { name: 'Blocking', pages: ['Blocklists', 'Allowed and blocked'] },
  { name: 'System', pages: ['Cluster', 'Settings'] },
]

const NavigationLink = chakra(InertLink, {
  base: {
    display: 'block',
    padding: { base: '12px 8px', md: '6px 8px' },
    borderRadius: '6px',
    _hover: { bg: 'hover', textDecoration: 'none' },
    _currentPage: { bg: 'hover', fontWeight: '600' },
  },
})

export function Sidebar({ state }: { state: MockState }) {
  return (
    <Flex as="aside" direction="column" flex="0 0 208px" bg="side" borderRight="1px solid" borderColor="line">
      <SidebarContent state={state} />
    </Flex>
  )
}

export function SidebarContent({ state }: { state: MockState }) {
  return (
    <Flex direction="column" gap="20px" flex="1" padding="14px 12px 16px">
      <InertLink
        alignSelf="flex-start"
        padding="2px 8px"
        borderRadius="6px"
        textStyle="wordmark"
        _hover={{ bg: 'hover', textDecoration: 'none' }}
      >
        minidns.
      </InertLink>
      <Flex as="nav" aria-label="Main" direction="column" gap="16px">
        <NavigationLink aria-current="page">Dashboard</NavigationLink>
        {groups.map((group) => (
          <Flex key={group.name} direction="column" gap="2px">
            <chakra.h3 padding="0 8px 2px" textStyle="tableHead" color="ink3">
              {group.name}
            </chakra.h3>
            {group.pages.map((page) => (
              <NavigationLink key={page}>{page}</NavigationLink>
            ))}
          </Flex>
        ))}
      </Flex>
      <Box mt="auto" px="8px" fontSize="12px" lineHeight="18px" color="ink3">
        {/* A fresh install is a single node. */}
        {state !== 'fresh' && (
          <>
            <p>
              Served by {servedBy.name}, a {servedBy.role.toLowerCase()}.
            </p>
            <p>The primary is {servedBy.primary}.</p>
          </>
        )}
        <p>Version {servedBy.version}</p>
      </Box>
    </Flex>
  )
}
