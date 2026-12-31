import { focusPageTitle } from './focus'

// Attached to the body of a table. When the row that has the focus is removed, the focus goes to the same control
// of the row in its place, or to the title of the page after the last row.
export function keepRowFocus(body: HTMLElement) {
  let focused: { key: string | undefined; row: number; control: number } | undefined

  function getRows() {
    return [...body.querySelectorAll<HTMLElement>('[data-row-key]')]
  }

  function getControls(row: HTMLElement | undefined) {
    return [...(row?.querySelectorAll<HTMLElement>('a, button, input') ?? [])]
  }

  function remember(event: FocusEvent) {
    const rows = getRows()
    // What stands below a row belongs to it. It is no control of the row, so -1 stands for the last one: "Edit".
    const row = rows.findLast((other) => other.contains(event.target as Node) || isBefore(other, event.target as Node))
    if (!row) return
    const control = getControls(row).indexOf(event.target as HTMLElement)
    focused = { key: row.dataset.rowKey, row: rows.indexOf(row), control }
  }

  // After a click elsewhere, a later change of the list must not take the focus.
  function forget() {
    focused = undefined
  }

  function restore() {
    if (!focused || document.activeElement !== document.body) return
    const rows = getRows()
    const sameRow = rows.find((other) => other.dataset.rowKey === focused?.key)
    const row = sameRow ?? rows[Math.min(focused.row, rows.length - 1)]
    // The rows of a table that has left the page are still in it.
    const next = body.isConnected ? getControls(row).at(focused.control) : undefined
    if (next) next.focus()
    else focusPageTitle()
  }

  const observer = new MutationObserver(restore)
  observer.observe(body, { childList: true, subtree: true })
  body.addEventListener('focusin', remember)
  document.addEventListener('pointerdown', forget)

  return () => {
    observer.disconnect()
    document.removeEventListener('pointerdown', forget)
    // A page shows an EmptyState instead of a table without rows.
    queueMicrotask(restore)
  }
}

function isBefore(row: Node, target: Node) {
  return Boolean(row.compareDocumentPosition(target) & Node.DOCUMENT_POSITION_FOLLOWING)
}
