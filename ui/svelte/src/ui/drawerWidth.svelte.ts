import { innerWidth } from 'svelte/reactivity/window'
import { readSavedChoice, saveChoice } from '../savedChoice'

// One width for all drawers, remembered by this browser. Undefined until somebody chooses one.
let chosen = $state(Number(readSavedChoice('drawer-width')) || undefined)

// The part of the page that stays in sight beside a drawer.
const restOfPage = 240

export function getWidestDrawer(usual: number) {
  return Math.max(usual, (innerWidth.current ?? 0) - restOfPage)
}

// A drawer is never narrower than usual, because its content needs that.
export function getDrawerWidth(usual: number) {
  return Math.min(Math.max(chosen ?? usual, usual), getWidestDrawer(usual))
}

export function resizeDrawer(width: number, usual: number) {
  chosen = Math.round(Math.min(Math.max(width, usual), getWidestDrawer(usual)))
}

export function saveDrawerWidth() {
  saveChoice('drawer-width', String(chosen ?? ''))
}

export function resetDrawerWidth() {
  chosen = undefined
  saveDrawerWidth()
}
