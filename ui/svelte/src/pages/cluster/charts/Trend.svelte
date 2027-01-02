<!-- A number, and beside it how it changed. -->
<script lang="ts">
  import type { Values } from '../../../api/measurements'
  import { drawLine } from './draw'

  interface Props {
    text: string
    values: Values
    // The ends of the scale, the same for every node.
    from?: number
    to: number
  }
  let { text, values, from = 0, to }: Props = $props()

  const width = 64

  // More points than this cannot be told apart.
  const few = $derived(values.filter((_, index) => index % Math.ceil(values.length / 32) === 0))

  function getX(index: number) {
    return 1 + (index * (width - 2)) / (few.length - 1)
  }

  function getY(value: number) {
    return 18 - Math.min(1, Math.max(0, (value - from) / (to - from))) * 16
  }
</script>

<span class="trend">
  <span class="number">{text}</span>
  <svg aria-hidden="true" {width} height="20"><path d={drawLine(few, getX, getY)} /></svg>
</span>

<style>
  .trend {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    /* Not on the baseline, where it would make the row higher than others. */
    vertical-align: top;
  }

  .number {
    min-width: 56px;
    font-variant-numeric: tabular-nums;
  }

  path {
    fill: none;
    stroke: var(--bar-answered);
    stroke-width: 1.5;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  @media (width < 768px) {
    .number {
      min-width: 0;
    }

    svg {
      display: none;
    }
  }
</style>
