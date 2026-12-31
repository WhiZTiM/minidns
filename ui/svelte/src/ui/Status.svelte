<!-- A mark and words. It takes the size of the text around it. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Mark, { type MarkKind } from './Mark.svelte'
  import Text from './Text.svelte'
  import type { Content } from './types'

  interface Props {
    // Without a mark the words line up with those that have one.
    kind?: MarkKind
    // A quiet second line.
    detail?: Content
    // In a column where the other words have no mark, so that the words still line up.
    isMarkLast?: boolean
    children: Snippet
  }
  let { kind, detail, isMarkLast, children }: Props = $props()
</script>

<span class={['status', { 'mark-last': isMarkLast }]}>
  {#if kind}<Mark {kind} />{:else}<span class="no-mark"></span>{/if}
  <span class="words">
    {@render children()}
    {#if detail}<span class="detail small secondary"><Text content={detail} /></span>{/if}
  </span>
</span>

<style>
  .status {
    display: inline-flex;
    align-items: baseline;
    gap: 8px;
    max-width: 100%;
  }

  .mark-last {
    flex-direction: row-reverse;
  }

  .no-mark {
    flex: none;
    width: 10px;
  }

  /* On a phone nothing stands above it to line up with. */
  @media (width < 768px) {
    .no-mark {
      display: none;
    }
  }

  .words {
    min-width: 0;
    text-wrap-style: pretty;
  }

  .detail {
    display: block;
    font-weight: 400;
  }
</style>
