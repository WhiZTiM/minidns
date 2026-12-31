<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import Status from './Status.svelte'
  import Text from './Text.svelte'
  import type { Action, Content } from './types'

  interface Props {
    title: Content
    // Left out if there is nothing yet. Then the action is the next thing to do, so it is the primary button.
    kind?: 'filtered' | 'failed'
    // One more sentence.
    children?: Snippet
    action?: Action
  }
  let { title, kind, children, action }: Props = $props()
</script>

{#snippet words()}
  <span class={['title', { failed: kind === 'failed' }]}><Text content={title} /></span>
{/snippet}

<div class="empty" role={kind && 'status'}>
  {#if kind === 'failed'}<Status kind="bad">{@render words()}</Status>{:else}{@render words()}{/if}
  <div class={['rest', { failed: kind === 'failed' }]}>
    {#if children}<div class="secondary">{@render children()}</div>{/if}
    {#if action}
      <div class="action">
        <Button
          look={kind ? 'plain' : 'primary'}
          href={action.href}
          disabled={action.disabled}
          onclick={action.onChoose}
        >
          {action.text}
        </Button>
      </div>
    {/if}
  </div>
</div>

<style>
  .empty {
    padding: 24px 0;
    border-top: 1px solid var(--line-strong);
    border-bottom: 1px solid var(--line);
    text-wrap: pretty;
  }

  .title {
    font: 400 var(--type-sentence) var(--font-text);
  }

  .title.failed {
    font-weight: 600;
  }

  .rest {
    max-width: 560px;
  }

  /* Under the words, not under the mark. */
  .rest.failed {
    padding-left: 18px;
  }

  .secondary {
    margin-top: 4px;
  }

  .action {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
  }
</style>
