<script lang="ts">
  import { tick } from 'svelte'
  import { formatTime } from '../../format'
  import { thisDevice, type MockState } from '../../mockRedesign'
  import { blocking, extendPause, pauseBlocking, resumeBlocking } from '../../pause.svelte'
  import Button from '../../ui/Button.svelte'

  let { state, onExplain }: { state: MockState; onExplain: (name: string) => void } = $props()

  let buttons: HTMLElement

  const blocks = $derived(state === 'degraded' ? thisDevice.recentlyBlocked : [])
  const isPaused = $derived(blocking.pause !== null)
  const pauseText = $derived.by(() => {
    if (!blocking.pause) return 'Pause blocking for'
    const { until } = blocking.pause
    return until ? `Blocking is paused until ${formatTime(until)}.` : 'Blocking is paused.'
  })

  // Pausing and resuming replace the buttons. If one of them had the focus, the first new one gets it.
  $effect.pre(() => {
    void isPaused
    if (buttons?.contains(document.activeElement)) {
      tick().then(() => buttons.querySelector('button')?.focus())
    }
  })
</script>

<section class="panel" aria-label="This device">
  <div>
    <h2>Is a site not loading?</h2>
    <p class="small secondary">
      {#if blocks.length > 0}
        {blocks.length === 1 ? '1 name was' : `${blocks.length} names were`} blocked for this device, {thisDevice.name}
        at <code>{thisDevice.address}</code>, in the last 10 minutes.
      {:else}
        Nothing was blocked for this device, {thisDevice.name} at <code>{thisDevice.address}</code>, in
        the last 10 minutes. minidns is probably not the cause.
      {/if}
    </p>
  </div>

  {#if blocks.length > 0}
    <ul>
      {#each blocks as block (block.name)}
        <li>
          <code>{block.name}</code>
          <span class="time">{block.minutesAgo < 1 ? 'just now' : `${block.minutesAgo} min ago`}</span>
          <Button look="link" aria-label="Why? {block.name}" onclick={() => onExplain(block.name)}>Why?</Button>
        </li>
      {/each}
    </ul>
  {/if}

  <div class="pause">
    <p class="small secondary" role="status">{pauseText}</p>
    <div class="buttons" role="group" aria-label={pauseText} bind:this={buttons}>
      {#if isPaused}
        <Button look="primary" onclick={resumeBlocking}>Resume blocking</Button>
        {#if blocking.pause?.until}
          <Button onclick={() => extendPause(5)}>Add 5 min</Button>
        {/if}
      {:else}
        <Button onclick={() => pauseBlocking(5)}>5 min</Button>
        <Button onclick={() => pauseBlocking(30)}>30 min</Button>
        <Button onclick={() => pauseBlocking(null)}>Until I resume</Button>
      {/if}
    </div>
  </div>
</section>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 20px;
    border-radius: var(--radius-surface);
    outline: 1px solid transparent;
    background: var(--panel);
  }

  h2 {
    font: 600 var(--type-section-title) var(--font-text);
  }

  h2 + p {
    margin-top: 4px;
    text-wrap: pretty;
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
    /* The rule above a row is not part of its height. */
    min-height: calc(var(--control-height) + 1px);
    border-top: 1px solid var(--line-strong);
  }

  li code {
    flex: 1;
    min-width: 0;
  }

  .time {
    color: var(--text-caption);
    font-size: 0.75rem;
    white-space: nowrap;
  }

  .pause {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  /* The last one keeps its width beside the others. */
  .buttons > :global(:is(:not(:last-child), :only-child)) {
    flex: 1 1 0;
  }

  @media (width < 768px) {
    .panel {
      padding: 16px;
    }
  }
</style>
