type Theme = 'light' | 'dark'

const storageKey = 'theme'

function readInitialTheme(): Theme {
  const saved = localStorage.getItem(storageKey)
  if (saved === 'light' || saved === 'dark') return saved
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const theme = $state({ current: readInitialTheme() })
document.documentElement.dataset.theme = theme.current

export function getOtherTheme(): Theme {
  return theme.current === 'dark' ? 'light' : 'dark'
}

export function switchTheme() {
  theme.current = getOtherTheme()
  document.documentElement.dataset.theme = theme.current
  localStorage.setItem(storageKey, theme.current)
}
