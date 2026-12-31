import type { Content } from './types'

interface Toast {
  text: Content
  onUndo?: () => void
}

// There is one at most: a new one replaces the old.
export const toasts = $state<{ shown?: Toast }>({})

export function showToast(toast: Toast) {
  toasts.shown = toast
}
