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

// getScaleEnd rounds up to a number that is easy to read at the edge of a chart, and to halve.
export function getScaleEnd(value: number) {
  const power = 10 ** Math.floor(Math.log10(value || 1))
  return [1, 2, 4, 5, 10].map((factor) => factor * power).find((end) => end >= value)!
}
