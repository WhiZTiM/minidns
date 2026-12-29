import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Button } from '@chakra-ui/react/button'
import { Drawer } from '@chakra-ui/react/drawer'
import { Flex } from '@chakra-ui/react/flex'
import { Portal } from '@chakra-ui/react/portal'
import { Span } from '@chakra-ui/react/span'
import type { ReactNode } from 'react'
import { formatCount, formatMinutes, formatRange } from '../format'
import { CloseIcon } from '../icons'
import type { BlockedName, Range } from '../mock'
import { lastAsked } from '../mockRedesign'
import { InertLink } from './InertLink'
import { Mark } from './Mark'

interface WhyDrawerProps {
  blocked: BlockedName | undefined // Undefined while the drawer is closed.
  range: Range
  isAllowed: boolean
  onAllowedChange: (isAllowed: boolean) => void
  onClose: () => void
}

export function WhyDrawer({ blocked, range, isAllowed, onAllowedChange, onClose }: WhyDrawerProps) {
  return (
    <Drawer.Root
      open={blocked !== undefined}
      onOpenChange={(details) => !details.open && onClose()}
      placement="end"
      aria-label={blocked && `Why ${blocked.name} is blocked`}
    >
      <Portal>
        <Drawer.Backdrop />
        <Drawer.Positioner>
          {blocked && (
            <Drawer.Content padding={{ base: '20px 24px 0', md: '20px 24px 24px' }} gap="24px">
              <Flex align="flex-start" justify="space-between" gap="16px">
                <Box minWidth="0">
                  <chakra.p textStyle="small" color="ink3">
                    Why?
                  </chakra.p>
                  <chakra.h2
                    mt="2px"
                    fontFamily="mono"
                    fontSize="18px"
                    lineHeight="26px"
                    fontWeight="600"
                    overflowWrap="anywhere"
                  >
                    {blocked.name}
                  </chakra.h2>
                </Box>
                <Drawer.CloseTrigger asChild>
                  <Button variant="ghost" aria-label="Close" flex="none" width={{ base: '44px', md: '36px' }} px="0">
                    <CloseIcon />
                  </Button>
                </Drawer.CloseTrigger>
              </Flex>
              <Flex align="flex-start" gap="10px">
                <Mark kind="block" boxSize="14px" mt="6px" />
                <div>
                  <chakra.p fontSize="20px" lineHeight="26px" fontWeight="600">
                    Blocked
                  </chakra.p>
                  <chakra.p mt="4px" textStyle="sentence" color="ink2" textWrap="pretty">
                    The list {blocked.list} contains this name, so minidns answers that it does not exist. This applies
                    to every client.
                  </chakra.p>
                </div>
              </Flex>
              <chakra.dl borderTop="1px solid" borderColor="line2">
                <Fact term="List">
                  <InertLink variant="underline">{blocked.list}</InertLink>
                </Fact>
                <Fact term="Matching entry">
                  <Span textStyle="name">{blocked.name}</Span>
                  <Box fontSize="13px" color="ink2">
                    {blocked.entry.startsWith('||') ? 'Also covers its subdomains' : 'This name only'}
                  </Box>
                </Fact>
                <Fact term="Answer sent">
                  The name does not exist <Span color="ink3">(NXDOMAIN)</Span>
                </Fact>
                <Fact term="Asked">
                  <InertLink variant="underline">{formatCount(blocked.queries)} times</InertLink> in the{' '}
                  {formatRange(range)}
                </Fact>
                <Fact term="Last asked">
                  {formatMinutes(lastAsked.minutesAgo)} ago by {lastAsked.client}
                </Fact>
              </chakra.dl>
              {/* On a phone the buttons stay at the bottom of the screen, below the closing note. */}
              <Box
                order={{ base: '1', md: '0' }}
                position={{ base: 'sticky', md: 'static' }}
                bottom="0"
                padding={{ base: '8px 0 12px', md: '0' }}
                bg="over"
                borderTop={{ base: '1px solid', md: 'none' }}
                borderColor={{ base: 'line' }}
              >
                <Box role="status">
                  {isAllowed && (
                    <chakra.p mb="8px" textStyle="small" color="ink2">
                      Allowed now. A device may remember the old answer for up to a minute.
                    </chakra.p>
                  )}
                </Box>
                <Flex wrap="wrap" gap="8px">
                  <Button
                    variant={isAllowed ? 'outline' : 'solid'}
                    flex={{ base: '1 0 auto', md: 'none' }}
                    onClick={() => onAllowedChange(!isAllowed)}
                  >
                    {isAllowed ? 'Undo' : 'Allow this name'}
                  </Button>
                  <Button variant="outline" flex={{ base: '1 0 auto', md: 'none' }}>
                    Check what happens now
                  </Button>
                </Flex>
              </Box>
              <chakra.p mt="auto" textStyle="small" color="ink3" textWrap="pretty">
                This is the reason recorded with the queries. The settings may have changed since. After you allow a
                name, a device may remember the old answer for up to a minute.
              </chakra.p>
            </Drawer.Content>
          )}
        </Drawer.Positioner>
      </Portal>
    </Drawer.Root>
  )
}

function Fact({ term, children }: { term: string; children: ReactNode }) {
  return (
    <Flex gap="16px" py="8px" borderBottom="1px solid" borderColor="line">
      <chakra.dt flex="0 0 132px" color="ink2">
        {term}
      </chakra.dt>
      <chakra.dd minWidth="0" overflowWrap="anywhere">
        {children}
      </chakra.dd>
    </Flex>
  )
}
