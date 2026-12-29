<script lang="ts">
  import { Dialog } from 'bits-ui'
  import { SvelteSet } from 'svelte/reactivity'
  import { formatCount, formatMinutes } from '../format'
  import { lastAsked, type Dashboard, type Range } from '../mockRedesign'
  import Icon from './Icon.svelte'
  import PageLink from './PageLink.svelte'

  interface Props {
    blocked: Dashboard['topBlocked'][number] | undefined
    range: Range
    onClose: () => void
  }
  let { blocked, range, onClose }: Props = $props()

  const allowedNames = new SvelteSet<string>()
  const isAllowed = $derived(blocked !== undefined && allowedNames.has(blocked.name))
</script>

<Dialog.Root open={blocked !== undefined} onOpenChange={(isOpen) => !isOpen && onClose()}>
  <Dialog.Portal>
    <Dialog.Overlay class="scrim drawer-scrim" />
    {#if blocked}
      <Dialog.Content class="drawer" aria-label="Why {blocked.name} is blocked">
        <div class="head">
          <div class="title">
            <div class="small caption">Why?</div>
            <h2>{blocked.name}</h2>
          </div>
          <Dialog.Close class="plain-button icon-button" aria-label="Close"><Icon name="close" /></Dialog.Close>
        </div>

        <div class="result">
          <svg viewBox="0 0 10 10" width="14" height="14" aria-hidden="true"><path d="M.5 .5h9v9h-9Z" /></svg>
          <div>
            <h3>Blocked</h3>
            <p>
              The list {blocked.list} contains this name, so minidns answers that it does not exist. This applies to every client.
            </p>
          </div>
        </div>

        <dl>
          <div>
            <dt>List</dt>
            <dd><PageLink class="link">{blocked.list}</PageLink></dd>
          </div>
          <div>
            <dt>Matching entry</dt>
            <dd>
              <!-- An entry such as ||ads.example.com^ covers subdomains too. Only its name is shown. -->
              <span class="name">{blocked.entry.replace(/^\|\||\^$/g, '')}</span><br />
              <span class="covers">{blocked.entry.startsWith('||') ? 'Also covers its subdomains' : 'This name only'}</span>
            </dd>
          </div>
          <div>
            <dt>Answer sent</dt>
            <dd>The name does not exist <span class="caption">(NXDOMAIN)</span></dd>
          </div>
          <div>
            <dt>Asked</dt>
            <dd>
              <PageLink class="link">{formatCount(blocked.queries)} times</PageLink> in the last {range === '24h'
                ? '24 hours'
                : '7 days'}
            </dd>
          </div>
          <div>
            <dt>Last asked</dt>
            <dd>{formatMinutes(lastAsked.minutesAgo)} ago by {lastAsked.client}</dd>
          </div>
        </dl>

        <div class="actions">
          <div role="status">
            {#if isAllowed}
              <p class="small secondary">Allowed now. A device may remember the old answer for up to a minute.</p>
            {/if}
          </div>
          <div class="buttons">
            <!-- One button, so that it keeps the focus when it changes. -->
            <button
              class={['button', { primary: !isAllowed }]}
              type="button"
              onclick={() => (isAllowed ? allowedNames.delete(blocked.name) : allowedNames.add(blocked.name))}
            >
              {isAllowed ? 'Undo' : 'Allow this name'}
            </button>
            <button class="button" type="button">Check what happens now</button>
          </div>
        </div>

        <p class="foot small caption">
          This is the reason recorded with the queries. The settings may have changed since. After you allow a name, a
          device may remember the old answer for up to a minute.
        </p>
      </Dialog.Content>
    {/if}
  </Dialog.Portal>
</Dialog.Root>

<style>
  /* Bits UI renders these elements, so Svelte cannot scope their classes. */
  :global(.drawer) {
    position: fixed;
    inset: 0 0 0 auto;
    z-index: 10;
    display: flex;
    flex-direction: column;
    gap: 24px;
    width: var(--drawer-width);
    padding: 20px 24px 24px;
    overflow-y: auto;
    border-left: 1px solid var(--line2);
    background: var(--over);
  }

  @media (prefers-reduced-motion: no-preference) {
    :global(.drawer[data-state='open']) {
      animation: drawer-in 160ms ease-out;
    }

    :global(.drawer-scrim[data-state='open']) {
      animation: scrim-in 160ms ease-out;
    }
  }

  @keyframes -global-drawer-in {
    from {
      transform: translateX(16px);
      opacity: 0;
    }
  }

  @keyframes -global-scrim-in {
    from {
      opacity: 0;
    }
  }

  .head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  .title {
    min-width: 0;
  }

  h2 {
    margin-top: 2px;
    font-family: var(--font-names);
    font-size: var(--drawer-title-size);
    line-height: var(--drawer-title-line);
    overflow-wrap: anywhere;
  }

  .caption {
    color: var(--ink3);
  }

  .result {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }

  .result svg {
    flex: none;
    margin-top: 6px;
    fill: var(--block);
  }

  h3 {
    font-size: var(--result-size);
    line-height: var(--result-line);
  }

  .result p {
    margin-top: 4px;
    color: var(--ink2);
    font-size: var(--sentence-size);
    line-height: var(--sentence-line);
    text-wrap: pretty;
  }

  dl {
    border-top: 1px solid var(--line2);
  }

  dl > div {
    display: flex;
    gap: 16px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }

  dt {
    flex: 0 0 132px;
    color: var(--ink2);
  }

  dd {
    min-width: 0;
  }

  .covers {
    color: var(--ink2);
    font-size: var(--small-size);
  }

  .actions p {
    margin-bottom: 8px;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .foot {
    margin-top: auto;
    text-wrap: pretty;
  }

  /* On a phone the drawer fills the screen and its buttons stay at the bottom edge. */
  @media (width < 768px) {
    :global(.drawer) {
      width: 100%;
      padding-bottom: 0;
      border-left: 0;
    }

    .actions {
      position: sticky;
      bottom: 0;
      order: 1;
      padding: 8px 0 12px;
      border-top: 1px solid var(--line);
      background: var(--over);
    }

    .buttons > button {
      flex: 1 1 auto;
    }
  }
</style>
