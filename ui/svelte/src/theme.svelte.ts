export type Theme = 'light' | 'dark'

const storageKey = 'theme'

function readInitialTheme(): Theme {
  const saved = localStorage.getItem(storageKey)
  if (saved === 'light' || saved === 'dark') return saved
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const theme = $state({ current: readInitialTheme() })
document.documentElement.dataset.theme = theme.current

export function switchTheme() {
  theme.current = theme.current === 'dark' ? 'light' : 'dark'
  document.documentElement.dataset.theme = theme.current
  localStorage.setItem(storageKey, theme.current)
}
