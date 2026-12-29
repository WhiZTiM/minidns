import { chakra } from '@chakra-ui/react/styled-system'
import { Flex } from '@chakra-ui/react/flex'
import { InertLink } from './InertLink'
import { Mark } from './Mark'

// mock.ts has these two values only inside a sentence.
const outdatedList = { name: 'Trackers', days: 9 }

// Attention lists the problems that are not about a node. Those are in the rows of the nodes.
export function Attention() {
  return (
    <div>
      <chakra.h2 mb="4px" textStyle="smallHeading" color="ink3">
        Also needs attention
      </chakra.h2>
      <Flex align="baseline" justify="space-between" gap="16px" py="8px" borderBottom="1px solid" borderColor="line">
        <Flex as="p" align="baseline" gap="8px">
          <Mark kind="warn" />
          <span>
            The list {outdatedList.name} was last updated {outdatedList.days} days ago.
          </span>
        </Flex>
        <InertLink variant="underline">Open blocklists</InertLink>
      </Flex>
    </div>
  )
}
