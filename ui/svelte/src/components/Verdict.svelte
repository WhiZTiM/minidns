<script lang="ts">
  import { isPhone } from '../layout'
  import type { Summary } from '../summary'
  import Mark from './Mark.svelte'
  import SetupAddress from './SetupAddress.svelte'

  let { summary, isFresh }: { summary: Summary; isFresh: boolean } = $props()
</script>

<div class="verdict">
  <div class="mark"><Mark kind={summary.mark} size={isPhone.current ? 16 : 18} /></div>
  <div class="text">
    <h1>{summary.verdict}</h1>
    <p class={{ narrow: isFresh }}>{summary.sentence}</p>
    {#if isFresh}<SetupAddress />{/if}
  </div>
</div>

<style>
  .verdict {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }

  .mark {
    display: flex;
    align-items: center;
    height: var(--verdict-line);
  }

  .text {
    min-width: 0;
  }

  h1 {
    font-size: var(--verdict-size);
    line-height: var(--verdict-line);
    font-weight: 600;
    letter-spacing: -0.01em;
    text-wrap: balance;
  }

  p {
    margin-top: 4px;
    color: var(--ink2);
    font-size: var(--sentence-size);
    line-height: var(--sentence-line);
    text-wrap: pretty;
  }

  .narrow {
    max-width: 560px;
  }

  @media (width < 768px) {
    .verdict {
      gap: 10px;
    }
  }
</style>
