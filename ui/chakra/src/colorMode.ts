import { useLayoutEffect, useState } from 'react'

export type ColorMode = 'light' | 'dark'

const storageKey = 'color-mode'

function readInitialColorMode(): ColorMode {
  const stored = localStorage.getItem(storageKey)
  if (stored === 'light' || stored === 'dark') return stored
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

// useColorMode sets the class on <html> that the _dark condition of Chakra looks for.
export function useColorMode() {
  const [colorMode, setColorMode] = useState(readInitialColorMode)

  useLayoutEffect(() => {
    document.documentElement.classList.toggle('dark', colorMode === 'dark')
    document.documentElement.style.colorScheme = colorMode
  }, [colorMode])

  function toggleColorMode() {
    const next = colorMode === 'dark' ? 'light' : 'dark'
    localStorage.setItem(storageKey, next)
    setColorMode(next)
  }

  return { colorMode, toggleColorMode }
}
