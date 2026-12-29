import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { Link } from '@chakra-ui/react/link'
import { Span } from '@chakra-ui/react/span'
import { Table } from '@chakra-ui/react/table'
import { useState } from 'react'
import { formatCount, formatRange } from '../format'
import type { Bucket, Range } from '../mock'
import { MirroredBars } from './MirroredBars'
import { Swatch } from './Swatch'

interface QueriesOverTimeProps {
  isEmpty: boolean
  buckets: Bucket[]
  range: Range
}

export function QueriesOverTime({ isEmpty, buckets, range }: QueriesOverTimeProps) {
  const [isTable, setIsTable] = useState(false)
  const [readIndex, setReadIndex] = useState<number | null>(null)
  const title = range === '24h' ? 'Queries per 30 minutes' : 'Queries per 3.5 hours'

  return (
    <Flex direction="column" gap="12px" mt="8px">
      <Flex wrap="wrap" align="baseline" gap="4px 20px" textStyle="small">
        <chakra.h3 flex={{ base: '1 1 100%', md: 'none' }} textStyle="smallHeading" color="ink3">
          {title}
        </chakra.h3>
        {!isTable && readIndex === null && (
          <>
            <LegendItem color="ans" textColor="ink2" text="Answered, above the line" />
            <LegendItem color="block" textColor="ink2" text="Blocked, below" />
          </>
        )}
        <Box role="status" display="contents">
          {!isTable && readIndex !== null && (
            <>
              <Span fontWeight="600">{describeTime(buckets, readIndex, range)}</Span>
              <LegendItem color="ans" textColor="ink" text={`${formatCount(buckets[readIndex].answered)} answered`} />
              <LegendItem color="block" textColor="ink" text={`${formatCount(buckets[readIndex].blocked)} blocked`} />
            </>
          )}
        </Box>
        {!isEmpty && (
          <Link asChild variant="underline" ml="auto">
            <button type="button" onClick={() => setIsTable(!isTable)}>
              {isTable ? 'Show as chart' : 'Show as table'}
            </button>
          </Link>
        )}
      </Flex>
      {isTable ? (
        <BucketTable title={title} buckets={buckets} />
      ) : (
        <Box position="relative">
          <MirroredBars
            label={`${title} over the ${formatRange(range)}. Answered above the line, blocked below.`}
            isEmpty={isEmpty}
            buckets={buckets}
            range={range}
            readIndex={readIndex}
            onRead={setReadIndex}
          />
          {isEmpty && (
            <chakra.p position="absolute" left="0" top="116px" textStyle="sentence" color="ink2">
              No queries yet. This page checks every 10 seconds.
            </chakra.p>
          )}
        </Box>
      )}
    </Flex>
  )
}

function LegendItem({ color, textColor, text }: { color: string; textColor: string; text: string }) {
  return (
    <Span display="inline-flex" alignItems="center" gap="6px" color={textColor} fontVariantNumeric="tabular-nums">
      <Swatch color={color} />
      {text}
    </Span>
  )
}

// The buckets of 7 days only say which day they belong to.
function describeTime(buckets: Bucket[], index: number, range: Range): string {
  const start = buckets[index].time
  // The last bucket ends 24 hours after the start of the first one, so at the same time of day.
  return range === '24h' ? `${start} to ${buckets[(index + 1) % buckets.length].time}` : start
}

function BucketTable({ title, buckets }: { title: string; buckets: Bucket[] }) {
  return (
    <Table.Root aria-label={title}>
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeader>Time</Table.ColumnHeader>
          <Table.ColumnHeader textAlign="end">Answered</Table.ColumnHeader>
          <Table.ColumnHeader textAlign="end">Blocked</Table.ColumnHeader>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {buckets.map((bucket, index) => (
          <Table.Row key={index}>
            <Table.Cell as="th" scope="row">
              {bucket.time}
            </Table.Cell>
            <Table.Cell textAlign="end" fontVariantNumeric="tabular-nums">
              {formatCount(bucket.answered)}
            </Table.Cell>
            <Table.Cell textAlign="end" fontVariantNumeric="tabular-nums">
              {formatCount(bucket.blocked)}
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  )
}
