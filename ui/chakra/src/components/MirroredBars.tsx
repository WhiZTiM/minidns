import { chakra } from '@chakra-ui/react/styled-system'
import { Box } from '@chakra-ui/react/box'
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { formatCount } from '../format'
import type { Bucket, Range } from '../mock'
import { useIsPhone } from '../useIsPhone'

const top = 8
const baseline = 168
const bottom = 208
const height = 252
const topCounts = [2_000, 5_000, 10_000, 20_000, 50_000]

// chooseTopCount returns the count at the top of the chart. A quarter of it fits below the baseline.
function chooseTopCount(buckets: Bucket[]): number {
  const needed = Math.max(...buckets.map((bucket) => Math.max(bucket.answered, bucket.blocked * 4)))
  return topCounts.find((count) => count >= needed) ?? topCounts[topCounts.length - 1]
}

// findTicks returns the buckets to label: every 6 hours by the clock, or the start of each day.
function findTicks(buckets: Bucket[], range: Range): number[] {
  return buckets.flatMap((bucket, i) => {
    const isTick =
      range === '24h'
        ? ['00:00', '06:00', '12:00', '18:00'].includes(bucket.time)
        : bucket.time !== buckets[i - 1]?.time
    return isTick ? [i] : []
  })
}

interface MirroredBarsProps {
  label: string
  isEmpty: boolean
  buckets: Bucket[]
  range: Range
  readIndex: number | null
  onRead: (index: number | null) => void
}

// MirroredBars draws answered queries above the baseline and blocked ones below. The pointer or the
// arrow keys choose the bucket that is read.
export function MirroredBars({ label, isEmpty, buckets, range, readIndex, onRead }: MirroredBarsProps) {
  const isPhone = useIsPhone()
  const container = useRef<HTMLDivElement>(null)
  const pointerArea = useRef<SVGRectElement>(null)
  const [width, setWidth] = useState(0)

  useLayoutEffect(() => {
    const element = container.current!
    setWidth(element.clientWidth)
    const observer = new ResizeObserver(() => setWidth(element.clientWidth))
    observer.observe(element)
    return () => observer.disconnect()
  }, [])

  // After a tap the value stays until a tap outside.
  useEffect(() => {
    const clear = (event: Event) => event.target !== pointerArea.current && onRead(null)
    document.addEventListener('pointerdown', clear)
    return () => document.removeEventListener('pointerdown', clear)
  }, [onRead])

  const plotWidth = Math.max(0, width - (isPhone ? 36 : 44))
  const slot = plotWidth / buckets.length
  const gap = isPhone ? 2 : 4
  const barWidth = Math.max(0, slot - gap)
  const topCount = isEmpty ? topCounts[0] : chooseTopCount(buckets)
  const toPixels = (count: number) => (count / topCount) * (baseline - top)
  const ticks = findTicks(buckets, range)
  const midnight = range === '24h' ? buckets.findIndex((bucket) => bucket.time === '00:00') * slot : null

  function handlePointer(event: PointerEvent<SVGRectElement>) {
    const offset = event.clientX - event.currentTarget.getBoundingClientRect().left
    onRead(Math.min(buckets.length - 1, Math.max(0, Math.floor(offset / slot))))
  }

  function handleKeyDown(event: KeyboardEvent) {
    const last = buckets.length - 1
    const targets: Record<string, number> = {
      ArrowLeft: readIndex === null ? last : Math.max(0, readIndex - 1),
      ArrowRight: readIndex === null ? 0 : Math.min(last, readIndex + 1),
      Home: 0,
      End: last,
    }
    if (event.key in targets) {
      event.preventDefault()
      onRead(targets[event.key])
    }
  }

  const drawAnswered = (bucket: Bucket, i: number) => {
    const barHeight = toPixels(bucket.answered)
    return <rect key={i} x={i * slot + gap / 2} y={baseline - 1 - barHeight} width={barWidth} height={barHeight} rx="1" />
  }

  // Chakra would turn the width and height of a shape into styles. They are attributes here, and the
  // groups around the shapes give the colours.
  return (
    // Browsers draw their own outline around an SVG that got the focus by a tap.
    <Box ref={container} css={{ '& svg:focus:not(:focus-visible)': { outline: 'none' } }}>
      <svg
        role="img"
        aria-label={label}
        tabIndex={isEmpty ? undefined : 0}
        width={width}
        height={height}
        onKeyDown={isEmpty ? undefined : handleKeyDown}
        onBlur={() => onRead(null)}
      >
        {readIndex !== null && (
          <chakra.g fill="hover">
            <rect x={readIndex * slot} y={top} width={slot} height={bottom - top} />
          </chakra.g>
        )}
        <chakra.g stroke="line">
          {[top, (top + baseline) / 2, bottom].map((y) => (
            <path key={y} d={`M0 ${y + 0.5}H${plotWidth}`} />
          ))}
        </chakra.g>
        <chakra.g fill="ink3" fontSize="11px" textAnchor="end">
          <text x={width} y={top + 4}>
            {formatCount(topCount)}
          </text>
          <text x={width} y={(top + baseline) / 2 + 4}>
            {formatCount(topCount / 2)}
          </text>
          <text x={width} y={baseline + 4}>
            0
          </text>
          <text x={width} y={bottom + 4}>
            {formatCount(topCount / 4)}
          </text>
        </chakra.g>
        <chakra.g stroke="line2">
          {midnight !== null && <path d={`M${midnight} ${top}V244`} />}
          {ticks.map((i) => i * slot !== midnight && <path key={i} d={`M${i * slot} ${bottom}v5`} />)}
        </chakra.g>
        {!isEmpty && (
          <>
            <chakra.g fill="ans">{buckets.map((bucket, i) => i !== readIndex && drawAnswered(bucket, i))}</chakra.g>
            {readIndex !== null && <chakra.g fill="ink">{drawAnswered(buckets[readIndex], readIndex)}</chakra.g>}
            <chakra.g fill="block">
              {buckets.map((bucket, i) => (
                <rect
                  key={i}
                  x={i * slot + gap / 2}
                  y={baseline + 1}
                  width={barWidth}
                  height={toPixels(bucket.blocked)}
                  rx="1"
                />
              ))}
            </chakra.g>
          </>
        )}
        <chakra.g stroke="ink3">
          <path d={`M0 ${baseline}H${plotWidth}`} />
        </chakra.g>
        <chakra.g fill="ink2" fontSize="12px">
          {ticks.map((i) => (
            <text key={i} x={i * slot + 5} y="226">
              {buckets[i].time}
            </text>
          ))}
        </chakra.g>
        {midnight !== null && (
          <chakra.g fill="ink3" fontSize="12px">
            <text x="0" y="243">
              Yesterday
            </text>
            <text x={midnight + 5} y="243">
              Today
            </text>
          </chakra.g>
        )}
        {!isEmpty && (
          <rect
            ref={pointerArea}
            y={top}
            width={plotWidth}
            height={bottom - top}
            fill="transparent"
            onPointerDown={handlePointer}
            onPointerMove={(event) => event.pointerType !== 'touch' && handlePointer(event)}
            onPointerLeave={(event) => event.pointerType !== 'touch' && onRead(null)}
          />
        )}
      </svg>
    </Box>
  )
}
