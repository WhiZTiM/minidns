import type { Attachment } from 'svelte/attachments'

// The step that somebody points at. All charts of a page share it, so that each shows the same moment.
export class Reading {
  index = $state<number | null>(null)
  // The lines that are pointed at, and clicked, in a legend. The other lines fade.
  pointedSeries = $state<string | null>(null)
  keptSeries = $state<string | null>(null)
  clearSeries = $derived(this.pointedSeries ?? this.keptSeries)

  // toggleSeries keeps a line clear until it is clicked again, or another one is.
  toggleSeries(name: string) {
    this.keptSeries = this.keptSeries === name ? null : name
    // The pointer is still on it, and would hide that it was let go.
    this.pointedSeries = null
  }
}

// readSteps lets a pointer, a finger and the arrow keys choose a step of a chart. The steps share `getWidth`, which
// starts at the left edge of the element.
export function readSteps(reading: Reading, count: number, getWidth: () => number): Attachment<SVGSVGElement> {
  return (chart) => {
    function readAt(event: PointerEvent) {
      const share = (event.clientX - chart.getBoundingClientRect().left) / getWidth()
      reading.index = share >= 0 && share < 1 ? Math.floor(share * count) : null
    }

    function readWithMouse(event: PointerEvent) {
      if (event.pointerType !== 'touch') readAt(event)
    }

    function stopWithMouse(event: PointerEvent) {
      if (event.pointerType !== 'touch') stop()
    }

    function readWithKeys(event: KeyboardEvent) {
      const last = count - 1
      const index = reading.index ?? last
      const targets: Record<string, number> = {
        ArrowLeft: Math.max(0, index - 1),
        ArrowRight: Math.min(last, index + 1),
        Home: 0,
        End: last,
      }
      const target = targets[event.key]
      if (target === undefined) return
      event.preventDefault()
      reading.index = target
    }

    function stop() {
      reading.index = null
    }

    chart.addEventListener('pointerdown', readAt)
    chart.addEventListener('pointermove', readWithMouse)
    chart.addEventListener('pointerleave', stopWithMouse)
    chart.addEventListener('keydown', readWithKeys)
    chart.addEventListener('blur', stop)
    return () => {
      chart.removeEventListener('pointerdown', readAt)
      chart.removeEventListener('pointermove', readWithMouse)
      chart.removeEventListener('pointerleave', stopWithMouse)
      chart.removeEventListener('keydown', readWithKeys)
      chart.removeEventListener('blur', stop)
    }
  }
}
