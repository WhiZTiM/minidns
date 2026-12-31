// The address says which page, tab, drawer and filter is shown, so that each can be linked to and Back works.

import { keepScroll, restoreScroll } from './scrollPlace'

interface Question {
  // What was changed: "Ads". Or true, if it has no name.
  about: string | true
  leave: () => void
}

export const route = $state({ path: location.pathname, query: new URLSearchParams(location.search) })

// Asked by LeaveDialog.
export const leaving = $state<{ question?: Question }>({})

const unsaved = new Set<() => string | boolean | undefined>()

// The place of the page in the history, to know how far Back went.
let position: number = history.state?.position ?? 0
let isGoingBack = false
history.replaceState({ ...history.state, position }, '')
restoreScroll(position)

window.addEventListener('popstate', (event) => {
  isGoingBack = false
  const steps = (event.state?.position ?? 0) - position
  if (steps === 0) return
  if (getUnsaved()) {
    // The browser has gone back already, so return first and ask then.
    history.go(-steps)
    leave(() => history.go(steps))
    return
  }
  keepScroll(position)
  position += steps
  show()
  restoreScroll(position)
})

window.addEventListener('pagehide', () => keepScroll(position))

window.addEventListener('beforeunload', (event) => {
  if (getUnsaved()) event.preventDefault()
})

function show(address: URL | Location = location) {
  route.path = address.pathname
  // The same filters stay the same object, so that a page does not load again when a drawer opens.
  const query = new URLSearchParams(address.search)
  if (query.toString() !== route.query.toString()) route.query = query
}

function getUnsaved() {
  for (const getChanged of unsaved) {
    const changed = getChanged()
    if (changed) return changed
  }
}

// go opens an address of the UI. A link does it by itself.
export function go(href: string) {
  if (href === location.pathname + location.search) return
  leave(() => {
    keepScroll(position)
    position += 1
    history.pushState({ position, openedFrom: location.pathname + location.search }, '', href)
    show()
  })
}

// closeTo closes a drawer or a form that has its own address, so that Back does not open it again. It returns to the
// page that it was opened from. If that is not `href`, as after a direct visit, `href` takes its place.
export function closeTo(href: string) {
  if (isGoingBack) return
  leave(() => {
    const { openedFrom } = history.state
    if (openedFrom && isSameAddress(openedFrom, href)) {
      isGoingBack = true
      history.back()
      // The browser goes back a moment later.
      show(new URL(href, location.origin))
      return
    }
    history.replaceState(history.state, '', href)
    show()
  })
}

// A space in a filter can be written in two ways.
function isSameAddress(one: string, other: string) {
  const [first, second] = [one, other].map((href) => new URL(href, location.origin))
  return first.pathname === second.pathname && first.searchParams.toString() === second.searchParams.toString()
}

// withQuery adds the filters of the shown address to a path. One that is undefined is left out.
export function withQuery(path: string, changes: Record<string, string | undefined> = {}) {
  const query = new URLSearchParams(route.query)
  for (const [name, value] of Object.entries(changes)) {
    if (value) query.set(name, value)
    else query.delete(name)
  }
  return query.size > 0 ? `${path}?${query}` : path
}

// getChoice reads a filter that has to be one of the keys of `choices`. Anything can stand in an address.
export function getChoice<Choice extends string>(name: string, choices: Record<Choice, unknown>) {
  const value = route.query.get(name)
  return value !== null && Object.hasOwn(choices, value) ? (value as Choice) : undefined
}

// setQuery changes filters without a new step for Back.
export function setQuery(changes: Record<string, string | undefined>) {
  history.replaceState(history.state, '', withQuery(route.path, changes))
  show()
}

// followLink opens a link to the UI without loading it again.
export function followLink(event: MouseEvent) {
  const link = (event.target as Element).closest('a')
  const isForBrowser = event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey
  if (!link?.href || event.defaultPrevented || isForBrowser) return
  if (link.target || link.hasAttribute('download') || link.origin !== location.origin) return
  event.preventDefault()
  go(link.pathname + link.search)
}

// askBeforeLeaving asks before the page is left while there are changes. Call it while a component starts, with a
// function that says what was changed, or true. Drawer does it for its hasChanges.
export function askBeforeLeaving(getChanged: () => string | boolean | undefined) {
  $effect(() => {
    unsaved.add(getChanged)
    return () => unsaved.delete(getChanged)
  })
}

// leave runs `then`, after a question if there are unsaved changes.
export function leave(then: () => void) {
  const about = getUnsaved()
  if (about) leaving.question = { about, leave: then }
  else then()
}

export function discardChanges() {
  const then = leaving.question?.leave
  leaving.question = undefined
  unsaved.clear()
  then?.()
}
