<script lang="ts">
  import { tick } from 'svelte'
  import { formatTime } from '../format'
  import { thisDevice, type MockState } from '../mockRedesign'
  import { blocking, extendPause, pauseBlocking, resumeBlocking } from '../pause.svelte'

  let { state, onExplain }: { state: MockState; onExplain: (name: string) => void } = $props()

  const blocks = $derived(state === 'degraded' ? thisDevice.recentlyBlocked : [])
  const isPaused = $derived(blocking.pause !== null)
  const pauseText = $derived.by(() => {
    if (!blocking.pause) return 'Pause blocking for'
    const { until } = blocking.pause
    return until ? `Blocking is paused until ${formatTime(until)}.` : 'Blocking is paused.'
  })

  let buttons: HTMLElement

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
        at <span class="address">{thisDevice.address}</span>, in the last 10 minutes.
      {:else}
        Nothing was blocked for this device, {thisDevice.name} at <span class="address">{thisDevice.address}</span>, in
        the last 10 minutes. minidns is probably not the cause.
      {/if}
    </p>
  </div>

  {#if blocks.length > 0}
    <ul>
      {#each blocks as block (block.name)}
        <li>
          <span class="name">{block.name}</span>
          <span class="time">{block.minutesAgo < 1 ? 'just now' : `${block.minutesAgo} min ago`}</span>
          <button class="link" type="button" aria-label="Why? {block.name}" onclick={() => onExplain(block.name)}>
            Why?
          </button>
        </li>
      {/each}
    </ul>
  {/if}

  <div class="pause">
    <p class="small secondary" role="status">{pauseText}</p>
    <div class="buttons" role="group" aria-label={pauseText} bind:this={buttons}>
      {#if isPaused}
        <button class="button primary wide" type="button" onclick={resumeBlocking}>Resume blocking</button>
        {#if blocking.pause?.until}
          <button class="button" type="button" onclick={() => extendPause(5)}>Add 5 min</button>
        {/if}
      {:else}
        <button class="button wide" type="button" onclick={() => pauseBlocking(5)}>5 min</button>
        <button class="button wide" type="button" onclick={() => pauseBlocking(30)}>30 min</button>
        <button class="button" type="button" onclick={() => pauseBlocking(null)}>Until I resume</button>
      {/if}
    </div>
  </div>
</section>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: var(--panel-padding);
    border-radius: var(--radius-panel);
    background: var(--panel);
  }

  h2 + p {
    margin-top: 4px;
    text-wrap: pretty;
  }

  .address {
    font-family: var(--font-names);
    font-size: 12px;
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
    /* The rule above a row is not part of its height. */
    min-height: calc(var(--row-height) + 1px);
    border-top: 1px solid var(--line2);
  }

  .name {
    flex: 1;
    min-width: 0;
  }

  .time {
    color: var(--ink3);
    font-size: var(--caption-size);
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

  .wide {
    flex: 1 1 0;
  }
</style>
