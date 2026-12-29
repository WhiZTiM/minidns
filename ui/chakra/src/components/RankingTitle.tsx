import { chakra } from '@chakra-ui/react/styled-system'
import { Flex } from '@chakra-ui/react/flex'
import { InertLink } from './InertLink'

export function RankingTitle({ title, link }: { title: string; link: string }) {
  return (
    <Flex align="baseline" justify="space-between" gap="16px" mb="12px">
      <chakra.h2 textStyle="sectionHeading">{title}</chakra.h2>
      <InertLink variant="underline" fontSize="13px">
        {link}
      </InertLink>
    </Flex>
  )
}
