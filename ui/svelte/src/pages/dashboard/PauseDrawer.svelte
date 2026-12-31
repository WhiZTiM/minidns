<!-- The drawer that pauses blocking, with what was blocked for the device of the person who asks. -->
<script lang="ts">
  import type { BlockedForDevice } from '../../api/querylog'
  import type { Me } from '../../api/session'
  import { formatShortAge } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Section from '../../ui/Section.svelte'

  interface Props {
    device: Me['device']
    // What was blocked for the device in the last 10 minutes. Undefined while it loads.
    blocks: BlockedForDevice[] | undefined
    // Null pauses until someone resumes.
    onPause: (minutes: number | null) => void
    onExplain: (name: string) => void
    onClose: () => void
  }
  let { device, blocks, onPause, onExplain, onClose }: Props = $props()
</script>

<Drawer title="Pause ad blocking?" {onClose}>
  <div class="pause">
    <p>Nothing is blocked for any device during the pause.</p>
    <p class="small secondary" id="pause-for">Pause for</p>
    <div class="buttons" role="group" aria-labelledby="pause-for">
      <Button onclick={() => onPause(5)}>5 min</Button>
      <Button onclick={() => onPause(30)}>30 min</Button>
      <Button onclick={() => onPause(null)}>Until I resume</Button>
    </div>
  </div>

  {#if blocks}
    <Section title="Blocked for this device" isQuiet>
      <p class="small secondary">
        {#if blocks.length > 0}
          {blocks.length === 1 ? '1 name was' : `${blocks.length} names were`} blocked for this device, {device.name}
          at <code>{device.address}</code>, in the last 10 minutes.
        {:else}
          Nothing was blocked for this device, {device.name} at <code>{device.address}</code>, in
          the last 10 minutes. minidns is probably not the cause.
        {/if}
      </p>
      {#if blocks.length > 0}
        <ul>
          {#each blocks as block (block.name)}
            <li>
              <code>{block.name}</code>
              <span class="time">{formatShortAge(block.time)}</span>
              <Button look="link" aria-label="Why? {block.name}" onclick={() => onExplain(block.name)}>Why?</Button>
            </li>
          {/each}
        </ul>
      {/if}
    </Section>
  {/if}
</Drawer>

<style>
  .pause {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .pause > p:first-child {
    margin-bottom: 4px;
    text-wrap: pretty;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  /* The last one keeps its width beside the others. */
  .buttons > :global(:not(:last-child)) {
    flex: 1 1 0;
  }

  p {
    text-wrap: pretty;
  }

  ul {
    margin-top: 12px;
    border-bottom: 1px solid var(--line);
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
    /* The rule above a row is not part of its height. */
    min-height: calc(var(--control-height) + 1px);
    border-top: 1px solid var(--line);
  }

  li:first-child {
    border-top-color: var(--line-strong);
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
</style>
