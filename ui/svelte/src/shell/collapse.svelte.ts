import { MediaQuery } from 'svelte/reactivity'
import { readSavedChoice, saveChoice } from '../savedChoice'

const storageKey = 'sidebar'

const isNarrow = new MediaQuery('(width < 1000px)')
let choice = $state(readSavedChoice(storageKey))

// The width of the window decides until somebody has chosen.
export function isSidebarCollapsed(): boolean {
  if (choice === 'open' || choice === 'collapsed') return choice === 'collapsed'
  return isNarrow.current
}

export function toggleSidebar() {
  choice = isSidebarCollapsed() ? 'open' : 'collapsed'
  saveChoice(storageKey, choice)
}
