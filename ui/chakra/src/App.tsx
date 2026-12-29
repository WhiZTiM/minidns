import { Box } from '@chakra-ui/react/box'
import { Flex } from '@chakra-ui/react/flex'
import { useState } from 'react'
import { useColorMode } from './colorMode'
import { Dashboard } from './components/Dashboard'
import { PhoneMenu } from './components/PhoneMenu'
import { SearchField } from './components/SearchField'
import { Sidebar } from './components/Sidebar'
import { TopBar } from './components/TopBar'
import { getMockState } from './mockRedesign'
import { useIsPhone } from './useIsPhone'
import { usePause } from './usePause'

const state = getMockState()

export function App() {
  const isPhone = useIsPhone()
  const { colorMode, toggleColorMode } = useColorMode()
  const [isMenuOpen, setMenuOpen] = useState(false)
  const pauseControl = usePause()

  return (
    <Flex minHeight="100dvh">
      {!isPhone && <Sidebar state={state} />}
      <Flex direction="column" flex="1" minWidth="0">
        <TopBar
          state={state}
          isPaused={pauseControl.pause !== null}
          colorMode={colorMode}
          onToggleColorMode={toggleColorMode}
          onOpenMenu={() => setMenuOpen(true)}
        />
        <Dashboard state={state} pauseControl={pauseControl} />
        {isPhone && (
          <Box
            position="sticky"
            bottom="0"
            mt="auto"
            padding="8px 16px 12px"
            bg="bg"
            borderTop="1px solid"
            borderColor="line"
          >
            <SearchField placeholder="Check a name" />
          </Box>
        )}
      </Flex>
      <PhoneMenu state={state} isOpen={isPhone && isMenuOpen} onClose={() => setMenuOpen(false)} />
    </Flex>
  )
}
