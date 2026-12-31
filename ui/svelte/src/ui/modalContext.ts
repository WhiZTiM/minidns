import { hasContext, setContext } from 'svelte'

// Inside a drawer or a dialog headings are one level lower, and a form has its buttons at the bottom.
const key = 'modal'

export function markModal() {
  setContext(key, true)
}

export function isInModal() {
  return hasContext(key)
}
