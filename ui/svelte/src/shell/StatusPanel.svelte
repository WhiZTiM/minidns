<!-- The state in the top bar, and the nodes behind it. -->
<script lang="ts">
  import { Popover } from 'bits-ui'
  import { MediaQuery } from 'svelte/reactivity'
  import type { Cluster, ClusterNode } from '../api/cluster'
  import { isAtLeast, type Me } from '../api/session'
  import { formatMinutes } from '../format'
  import { blocking, pauseBlocking, resumeBlocking } from '../pause.svelte'
  import type { Summary } from '../summary'
  import Button from '../ui/Button.svelte'
  import Icon from '../ui/Icon.svelte'
  import Mark from '../ui/Mark.svelte'
  import Menu from '../ui/Menu.svelte'

  let { cluster, me, summary }: { cluster: Cluster; me: Me; summary: Summary } = $props()

  // Leaves the room to the search.
  const isNarrow = new MediaQuery('width < 1120px')

  let isOpen = $state(false)

  function describeNode({ role, silentMinutes }: ClusterNode) {
    if (silentMinutes !== undefined) return `No answer for ${formatMinutes(silentMinutes)}`
    return role === 'Standby' && cluster.primary ? `Answering, in step with ${cluster.primary}` : 'Answering'
  }
</script>

<Popover.Root bind:open={isOpen}>
  <Popover.Trigger>
    {#snippet child({ props })}
      <Button {...props} look="borderless">
        <Mark kind={summary.mark} />
        {isNarrow.current ? summary.shortStatus : summary.status}
        <Icon name="chevron" size={14} />
      </Button>
    {/snippet}
  </Popover.Trigger>
  <Popover.Content strategy="fixed" sideOffset={6} collisionPadding={8} align="end">
    {#snippet child({ props, wrapperProps, open })}
      {#if open}
        <div {...wrapperProps}>
          <div {...props} aria-label="Status" class="panel">
            <strong>{summary.status}</strong>
            <ul class="rows">
              {#each cluster.nodes as node (node.name)}
                <li>
                  <Mark kind={node.silentMinutes === undefined ? 'ok' : 'bad'} />
                  <div>
                    <strong><code>{node.name}</code></strong>
                    {#if cluster.nodes.length > 1}<span class="secondary">{node.role}</span>{/if}
                    <p class="small secondary">{describeNode(node)}</p>
                  </div>
                </li>
              {/each}
            </ul>
            <div class="end">
              <a href="/cluster" onclick={() => (isOpen = false)}>Open cluster</a>
              {#if !isAtLeast(me, 'editor')}
                <!-- The status above says it when blocking is paused. -->
              {:else if blocking.pause}
                <Button onclick={resumeBlocking}>Resume blocking</Button>
              {:else}
                <Menu
                  items={[
                    { text: 'For 5 minutes', onChoose: () => pauseBlocking(5) },
                    { text: 'For 30 minutes', onChoose: () => pauseBlocking(30) },
                    { text: 'Until I resume', onChoose: () => pauseBlocking(null) },
                  ]}
                >
                  Pause blocking
                </Menu>
              {/if}
            </div>
          </div>
        </div>
      {/if}
    {/snippet}
  </Popover.Content>
</Popover.Root>

<style>
  .panel {
    /* Bits UI copies it to the element that it places. */
    z-index: var(--layer-list);
    display: flex;
    flex-direction: column;
    gap: 12px;
    width: min(340px, calc(100vw - 16px));
    max-height: var(--bits-floating-available-height);
    padding: 16px;
    overflow-y: auto;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-surface);
    outline: 0;
    background: var(--overlay);
  }

  li {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  .end {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
</style>
