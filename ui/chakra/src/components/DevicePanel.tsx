import { chakra } from '@chakra-ui/react/styled-system'
import { Button } from '@chakra-ui/react/button'
import { Flex } from '@chakra-ui/react/flex'
import { Span } from '@chakra-ui/react/span'
import { useEffect, useRef } from 'react'
import { formatClock } from '../format'
import { thisDevice, type MockState } from '../mockRedesign'
import type { PauseControl } from '../usePause'
import { WhyButton } from './WhyButton'

interface DevicePanelProps {
  state: MockState
  pauseControl: PauseControl
  onAskWhy: (name: string) => void
}

// DevicePanel helps the person at this device whose site does not load.
export function DevicePanel({ state, pauseControl, onAskWhy }: DevicePanelProps) {
  const blocked = state === 'degraded' ? thisDevice.recentlyBlocked : []
  const device = (
    <>
      this device, {thisDevice.name} at{' '}
      <Span fontFamily="mono" fontSize="12px">
        {thisDevice.address}
      </Span>
      , in the last 10 minutes.
    </>
  )

  return (
    <Flex
      as="section"
      aria-label="This device"
      direction="column"
      gap="16px"
      padding={{ base: '16px', md: '20px' }}
      bg="panel"
      borderRadius="8px"
    >
      <div>
        <chakra.h2 textStyle="sectionHeading">Is a site not loading?</chakra.h2>
        <chakra.p mt="4px" textStyle="small" color="ink2" textWrap="pretty">
          {blocked.length > 0 ? (
            <>
              {blocked.length} names were blocked for {device}
            </>
          ) : (
            <>Nothing was blocked for {device} minidns is probably not the cause.</>
          )}
        </chakra.p>
      </div>
      {blocked.length > 0 && (
        <ul>
          {blocked.map(({ name, minutesAgo }) => (
            <Flex
              as="li"
              key={name}
              align="center"
              gap="12px"
              minHeight={{ base: '45px', md: '37px' }} // 44 or 36, and the rule.
              borderTop="1px solid"
              borderColor="line2"
            >
              <Span flex="1" minWidth="0" textStyle="name" overflowWrap="anywhere">
                {name}
              </Span>
              <Span textStyle="caption" color="ink3" whiteSpace="nowrap">
                {minutesAgo} min ago
              </Span>
              <WhyButton name={name} onAsk={onAskWhy} />
            </Flex>
          ))}
        </ul>
      )}
      <PauseButtons {...pauseControl} />
    </Flex>
  )
}

function PauseButtons({ pause, start, addFiveMinutes, resume }: PauseControl) {
  const buttons = useRef<HTMLDivElement>(null)
  const wasPressed = useRef(false)
  const isPaused = pause !== null

  // The pressed button disappears, so the focus moves to the first one that replaces it.
  useEffect(() => {
    if (wasPressed.current) buttons.current?.querySelector('button')?.focus()
    wasPressed.current = false
  }, [isPaused])

  function press(action: () => void) {
    wasPressed.current = true
    action()
  }

  if (isPaused) {
    return (
      <Flex direction="column" gap="8px">
        <chakra.p textStyle="small" color="ink2">
          Blocking is paused{pause.until !== null && ` until ${formatClock(pause.until)}`}.
        </chakra.p>
        <Flex ref={buttons} wrap="wrap" gap="8px">
          <Button variant="solid" flex="1" onClick={() => press(resume)}>
            Resume blocking
          </Button>
          {pause.until !== null && (
            <Button variant="outline" onClick={addFiveMinutes}>
              Add 5 min
            </Button>
          )}
        </Flex>
      </Flex>
    )
  }
  return (
    <Flex direction="column" gap="8px">
      <chakra.p textStyle="small" color="ink2">
        Pause blocking for
      </chakra.p>
      <Flex ref={buttons} role="group" aria-label="Pause blocking for" wrap="wrap" gap="8px">
        <Button variant="outline" flex="1" onClick={() => press(() => start(5))}>
          5 min
        </Button>
        <Button variant="outline" flex="1" onClick={() => press(() => start(30))}>
          30 min
        </Button>
        <Button variant="outline" onClick={() => press(() => start(null))}>
          Until I resume
        </Button>
      </Flex>
    </Flex>
  )
}
