// How far each step of the history was scrolled. The browser would restore it before the page has its data.

const storageKey = 'scroll'
const places: number[] = JSON.parse(sessionStorage.getItem(storageKey) ?? '[]')

let stop = new AbortController()

history.scrollRestoration = 'manual'

export function keepScroll(position: number) {
  stop.abort()
  places[position] = scrollY
  sessionStorage.setItem(storageKey, JSON.stringify(places))
}

// restoreScroll scrolls to the old place as soon as the page is long enough, unless a person does something first.
export function restoreScroll(position: number) {
  const place = places[position] ?? 0
  const observer = new ResizeObserver(() => {
    scrollTo(0, place)
    if (Math.abs(scrollY - place) < 1) observer.disconnect()
  })
  stop = new AbortController()
  stop.signal.addEventListener('abort', () => observer.disconnect())
  observer.observe(document.documentElement)
  for (const type of ['wheel', 'touchstart', 'pointerdown', 'keydown']) {
    addEventListener(type, () => observer.disconnect(), { signal: stop.signal })
  }
  setTimeout(() => observer.disconnect(), 3000)
}
