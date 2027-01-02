import type { Values } from '../../../api/measurements'

// drawLine gives the path of a line, with a gap where there is no value. One value alone is a dot.
export function drawLine(values: Values, getX: (index: number) => number, getY: (value: number) => number) {
  return values
    .map((value, index) => {
      if (value === null) return ''
      const isStart = index === 0 || values[index - 1] === null
      return `${isStart ? 'M' : 'L'}${getX(index).toFixed(1)} ${getY(value).toFixed(1)}${isStart ? 'h0' : ''}`
    })
    .join('')
}

// drawBand gives the area between two lines that have their gaps at the same places.
export function drawBand(
  low: Values,
  high: Values,
  getX: (index: number) => number,
  getY: (value: number) => number,
) {
  const parts: number[][] = [[]]
  low.forEach((value, index) => {
    if (value === null) parts.push([])
    else parts.at(-1)!.push(index)
  })
  return parts
    .filter((part) => part.length > 1)
    .map((part) => {
      const top = part.map((index) => `${getX(index).toFixed(1)} ${getY(high[index]!).toFixed(1)}`)
      const bottom = part.toReversed().map((index) => `${getX(index).toFixed(1)} ${getY(low[index]!).toFixed(1)}`)
      return `M${[...top, ...bottom].join('L')}Z`
    })
    .join('')
}

// getScaleEnd rounds up to a number that is easy to read at the edge of a chart, and to halve.
export function getScaleEnd(value: number) {
  const power = 10 ** Math.floor(Math.log10(value || 1))
  return [1, 2, 4, 5, 10].map((factor) => factor * power).find((end) => end >= value)!
}
