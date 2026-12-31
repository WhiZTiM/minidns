<!-- The frame around a page of the first-run setup. There is no navigation, because there is nowhere to go yet. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Text from '../../ui/Text.svelte'
  import type { Content } from '../../ui/types'

  interface Props {
    title: string
    description: Content
    // Left out for a page beside the steps.
    step?: 1 | 2 | 3
    children: Snippet
  }
  let { title, description, step, children }: Props = $props()

  const steps = [1, 2, 3]
</script>

<svelte:head><title>{title} - minidns</title></svelte:head>

<main>
  <p class="wordmark">minidns.</p>
  <div class="stack">
    {#if step}
      <div class="steps">
        {#each steps as number (number)}<span class={{ reached: number <= step }}></span>{/each}
      </div>
    {/if}
    <div class="lines">
      {#if step}<p class="small caption">Step {step} of 3</p>{/if}
      <h1 tabindex="-1">{title}</h1>
      <p class="secondary"><Text content={description} /></p>
    </div>
    {@render children()}
  </div>
</main>

<style>
  main {
    gap: 32px;
    max-width: 480px;
    min-height: 100vh;
    margin: 0 auto;
    padding: 48px 16px;
  }

  .wordmark {
    font: 700 var(--type-section-title) var(--font-names);
    letter-spacing: -0.01em;
    text-align: center;
  }

  .steps {
    display: flex;
    gap: 4px;
  }

  /* A border, so that forced colours show it. */
  .steps span {
    flex: 1;
    border-top: 2px solid var(--line-strong);
  }

  .steps .reached {
    border-color: var(--text);
  }

  h1 {
    font: 600 var(--type-page-title) var(--font-text);
    outline: 0;
  }

  @media (width < 768px) {
    main {
      padding: 24px 16px 32px;
    }
  }
</style>
