<script lang="ts" module>
  export type MarkKind = keyof typeof shapes

  const square = 'M.5 .5h9v9h-9Z'
  const shapes = {
    ok: 'M5 0a5 5 0 0 1 0 10a5 5 0 0 1 0-10Z',
    warn: 'M5 .4 10 9.6H0Z',
    bad: square,
    blocked: square,
  }
</script>

<script lang="ts">
  let { kind, size = 10 }: { kind: MarkKind; size?: number } = $props()
</script>

<!-- The words beside a mark say what it means, so a screen reader skips the mark. -->
<svg class={kind} viewBox="0 0 10 10" width={size} height={size} aria-hidden="true"><path d={shapes[kind]} /></svg>

<style>
  svg {
    flex: none;
  }

  .ok {
    fill: var(--mark-ok);
  }

  .warn {
    fill: var(--mark-warn);
  }

  .bad {
    fill: var(--mark-bad);
  }

  .blocked {
    fill: var(--mark-blocked);
  }
</style>
