import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Grid } from '@chakra-ui/react/grid'
import { Span } from '@chakra-ui/react/span'
import { formatCount, formatShare } from '../format'
import type { Answers } from '../mockRedesign'
import { InertLink } from './InertLink'
import { Swatch } from './Swatch'

export function AnswerBar({ answers }: { answers: Answers }) {
  const total = answers.cache + answers.upstream + answers.blocked
  const segments = [
    { name: 'From cache', color: 'cache', count: answers.cache },
    { name: 'Asked upstream', color: 'up', count: answers.upstream },
    { name: 'Blocked', color: 'block', count: answers.blocked },
  ]
  const columns = segments.map((segment) => `minmax(0, ${segment.count}fr)`).join(' ')

  return (
    <Box flex="1" minWidth="0">
      <chakra.h3 mb="8px" textStyle="smallHeading" color="ink3">
        How they were answered
      </chakra.h3>
      <Grid templateColumns={columns} gap="2px" height="12px" aria-hidden>
        {segments.map((segment) => (
          <Box key={segment.name} bg={segment.color} borderRadius="2px" />
        ))}
      </Grid>
      {/* One row for each segment. With enough room, each item stands under its segment instead. */}
      <Grid as="ul" templateColumns={{ base: '1fr', lg: columns }} columnGap="2px" mt="8px">
        {segments.map((segment) => (
          <Flex
            as="li"
            key={segment.name}
            align="center"
            wrap={{ lg: 'wrap' }}
            columnGap="8px"
            minHeight={{ base: '33px', lg: '0' }} // 32 and the line.
            borderBottom={{ base: '1px solid', lg: 'none' }}
            borderColor={{ base: 'line' }}
            whiteSpace="nowrap"
            fontVariantNumeric="tabular-nums"
          >
            <Flex flex={{ base: '1', lg: '1 0 100%' }} align="center" gap="8px">
              <Box display={{ base: 'contents', lg: 'none' }}>
                <Swatch color={segment.color} />
              </Box>
              <Span fontSize={{ lg: '13px' }} lineHeight={{ lg: '18px' }} color={{ base: 'ink', lg: 'ink2' }}>
                {segment.name}
              </Span>
            </Flex>
            <InertLink variant="plain" fontSize={{ lg: '15px' }} fontWeight="600">
              {formatCount(segment.count)}
            </InertLink>
            <Span
              width={{ base: '48px', lg: 'auto' }}
              textAlign={{ base: 'end', lg: 'start' }}
              fontSize={{ lg: '15px' }}
              color="ink2"
            >
              {formatShare(segment.count / total)}
            </Span>
          </Flex>
        ))}
      </Grid>
    </Box>
  )
}
