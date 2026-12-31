<script lang="ts">
  import Icon from './Icon.svelte'
  import Mark from './Mark.svelte'
  import Text from './Text.svelte'
  import type { Content } from './types'

  interface Step {
    text: Content
    state: 'done' | 'now' | 'waiting' | 'failed'
    // Also what to do when it failed.
    detail?: Content
  }
  let { steps }: { steps: Step[] } = $props()

  const stateTexts = { done: 'Done', now: 'Now', waiting: '', failed: 'Failed' }

  const current = $derived(steps.find((step) => step.state === 'now' || step.state === 'failed'))
</script>

<ol>
  {#each steps as step, index (index)}
    <li class={step.state}>
      <span class="sign">
        {#if step.state === 'done'}<Icon name="check" size={14} />
        {:else if step.state === 'failed'}<Mark kind="bad" />
        {:else if step.state === 'now'}<span class="dot"></span>{/if}
      </span>
      <div class="words">
        <Text content={step.text} />
        {#if step.detail}<div class="detail small"><Text content={step.detail} /></div>{/if}
      </div>
      <span class="small secondary">{stateTexts[step.state]}</span>
    </li>
  {/each}
</ol>
<!-- The detail is not announced, because it may count. -->
<div class="visually-hidden" role="status">
  {#if current}{stateTexts[current.state]}: <Text content={current.text} />{:else}Done{/if}
</div>

<style>
  ol {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }

  .sign {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 14px;
    height: 1lh;
  }

  .done .sign {
    color: var(--mark-ok);
  }

  .dot {
    width: 6px;
    height: 6px;
    border: 3px solid var(--text);
    border-radius: 50%;
  }

  .words {
    flex: 1;
    min-width: 0;
  }

  .now .words,
  .failed .words {
    font-weight: 600;
  }

  .waiting .words {
    color: var(--text-caption);
  }

  .detail {
    font-weight: 400;
    text-wrap: pretty;
  }

  li:not(.waiting) .detail {
    color: var(--text-secondary);
  }
</style>
