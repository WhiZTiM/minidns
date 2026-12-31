import { getContext, setContext } from 'svelte'

// The fields of a form that a person may not change show their values as text.
const key = 'read only'

export function setReadOnly(isReadOnly: () => boolean) {
  setContext(key, isReadOnly)
}

// Call it while a field starts, and what it returns whenever the answer is needed.
export function readReadOnly(): () => boolean {
  return getContext(key) ?? (() => false)
}
