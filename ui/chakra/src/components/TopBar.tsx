import { Button } from '@chakra-ui/react/button'
import { Flex } from '@chakra-ui/react/flex'
import { Span } from '@chakra-ui/react/span'
import type { ColorMode } from '../colorMode'
import { ChevronIcon, MenuIcon, MoonIcon, SunIcon } from '../icons'
import { getNodes, user, type MockState } from '../mockRedesign'
import { useIsPhone } from '../useIsPhone'
import { Mark, type MarkKind } from './Mark'
import { SearchField } from './SearchField'

interface TopBarProps {
  state: MockState
  isPaused: boolean
  colorMode: ColorMode
  onToggleColorMode: () => void
  onOpenMenu: () => void
}

export function TopBar({ state, isPaused, colorMode, onToggleColorMode, onOpenMenu }: TopBarProps) {
  const isPhone = useIsPhone()
  const status = describeStatus(state, isPaused)

  return (
    <Flex
      as="header"
      align="center"
      gap={{ base: '4px', md: '8px' }}
      height="53px" // 52 and the line.
      padding={{ base: '0 8px 0 4px', md: '0 20px 0 32px' }}
      borderBottom="1px solid"
      borderColor="line"
    >
      {isPhone ? (
        <>
          <Button variant="ghost" aria-label="Menu" aria-haspopup="dialog" width="44px" px="0" onClick={onOpenMenu}>
            <MenuIcon />
          </Button>
          <Span textStyle="wordmark">minidns.</Span>
        </>
      ) : (
        <SearchField placeholder="Check a name, or find a client or group" flex="0 1 360px" minWidth="0" />
      )}
      <Button variant="ghost" ml="auto">
        <Mark kind={status.mark} />
        {isPhone ? status.short : status.text}
        <ChevronIcon />
      </Button>
      {!isPhone && (
        <>
          <Button
            variant="ghost"
            aria-label={`Switch to the ${colorMode === 'dark' ? 'light' : 'dark'} theme`}
            flex="none"
            width="36px"
            px="0"
            onClick={onToggleColorMode}
          >
            {colorMode === 'dark' ? <SunIcon /> : <MoonIcon />}
          </Button>
          <Button variant="ghost">
            {user.name}
            <Span color="ink3">{user.role}</Span>
            <ChevronIcon />
          </Button>
        </>
      )}
    </Flex>
  )
}

function describeStatus(state: MockState, isPaused: boolean): { mark: MarkKind; text: string; short: string } {
  if (state === 'degraded') {
    const silent = getNodes(state).filter((node) => node.queries === null)
    return {
      mark: 'warn',
      text: `Degraded: ${silent.map((node) => node.name).join(', ')} unreachable`,
      short: 'Degraded',
    }
  }
  if (isPaused) return { mark: 'warn', text: 'Blocking paused', short: 'Paused' }
  return { mark: 'ok', text: 'Healthy', short: 'Healthy' }
}
