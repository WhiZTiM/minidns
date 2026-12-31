<!-- The state in the top bar. It opens the nodes, and what else needs attention. -->
<script lang="ts">
  import { Popover } from 'bits-ui'
  import { MediaQuery } from 'svelte/reactivity'
  import type { Blocklist } from '../api/blocklists'
  import type { Cluster, ClusterNode } from '../api/cluster'
  import { isAtLeast, type Me } from '../api/session'
  import { formatAge, formatMinutes, formatTime } from '../format'
  import { blocking, resumeBlocking } from '../pause.svelte'
  import type { Status } from '../summary'
  import Button from '../ui/Button.svelte'
  import Icon from '../ui/Icon.svelte'
  import Mark from '../ui/Mark.svelte'

  interface Props {
    cluster: Cluster
    me: Me
    status: Status
    brokenLists: Blocklist[]
  }
  let { cluster, me, status, brokenLists }: Props = $props()

  // Leaves the room to the search.
  const isNarrow = new MediaQuery('width < 1120px')

  let isOpen = $state(false)

  function describeNode({ role, silentMinutes }: ClusterNode) {
    if (silentMinutes !== undefined) return `No answer for ${formatMinutes(silentMinutes)}`
    return role === 'Standby' && cluster.primary ? `Answering, in step with ${cluster.primary}` : 'Answering'
  }
</script>

{#snippet others()}<span class="secondary others">and {status.otherCount} more</span>{/snippet}

<Popover.Root bind:open={isOpen}>
  <Popover.Trigger>
    {#snippet child({ props })}
      <Button {...props} look="borderless">
        <Mark kind={status.mark} />
        {isNarrow.current ? status.shortText : status.text}
        {#if status.otherCount > 0 && !isNarrow.current}{@render others()}{/if}
        <Icon name="chevron" size={14} />
      </Button>
    {/snippet}
  </Popover.Trigger>
  <Popover.Content strategy="fixed" sideOffset={6} collisionPadding={8} align="end">
    {#snippet child({ props, wrapperProps, open })}
      {#if open}
        <div {...wrapperProps}>
          <div {...props} aria-label="Status" class="panel">
            <p><strong>{status.text}</strong> {#if status.otherCount > 0}{@render others()}{/if}</p>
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
              {#if blocking.pause}
                <li>
                  <Mark kind="warn" />
                  <div>
                    <strong>Blocking</strong>
                    <p class="small secondary">
                      Paused {blocking.pause.until ? `until ${formatTime(blocking.pause.until)}` : 'until someone resumes it'}
                    </p>
                  </div>
                </li>
              {/if}
              {#each brokenLists as list (list.id)}
                <li>
                  <Mark kind="warn" />
                  <div class="broken-list">
                    <strong>{list.name}</strong> <span class="secondary">Blocklist</span>
                    <p class="small secondary">
                      {list.updatedAt ? `Last updated ${formatAge(list.updatedAt)}` : 'Could not be fetched'}
                    </p>
                  </div>
                  <a href="/blocklists/{list.id}" onclick={() => (isOpen = false)}>Open list</a>
                </li>
              {/each}
            </ul>
            <div class="end">
              <a href="/cluster" onclick={() => (isOpen = false)}>Open cluster</a>
              {#if blocking.pause && isAtLeast(me, 'editor')}
                <Button onclick={resumeBlocking}>Resume ad blocking</Button>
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

  .others {
    font-weight: 400;
  }

  .broken-list {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  li a {
    flex: none;
  }

  .end {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
</style>
