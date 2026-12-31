<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import { isPhone } from './isPhone'
  import Menu from './Menu.svelte'
  import Text from './Text.svelte'
  import type { Action, Content } from './types'

  interface Props {
    // Also the title of the browser tab.
    title: string
    isName?: boolean
    description?: Content
    // For a person who may not change what is here. The page leaves its actions out.
    isReadOnly?: boolean
    // The pages that this one lies below.
    parents?: { text: string; href: string; isName?: boolean }[]
    tabs?: { text: string; href: string; count?: number }[]
    currentHref?: string
    // The primary button.
    action?: Action
    otherActions?: Action[]
    // A Select about the whole page.
    choice?: Snippet
    // The sections.
    children: Snippet
  }
  let {
    title,
    isName,
    description,
    isReadOnly,
    parents = [],
    tabs = [],
    currentHref,
    action,
    otherActions = [],
    choice,
    children,
  }: Props = $props()

  const actions = $derived(action ? [action, ...otherActions] : otherActions)
  // On a phone one button has room, and the others are in a menu beside it.
  const isShort = $derived(isPhone.current && actions.length > 1)
</script>

<svelte:head><title>{title} - minidns</title></svelte:head>

{#snippet button(shown: Action)}
  <Button
    look={shown === action ? 'primary' : 'plain'}
    href={shown.href}
    disabled={shown.disabled}
    onclick={shown.onChoose}
  >
    {shown.text}
  </Button>
{/snippet}

<main>
  <div class="head">
    <div class="lines">
      {#if parents.length > 0}
        <nav aria-label="You are in" class="parents small">
          {#each parents as parent, index (parent.href)}
            {#if index > 0}<span class="caption" aria-hidden="true">/</span>{/if}
            <a href={parent.href}>{#if parent.isName}<code>{parent.text}</code>{:else}{parent.text}{/if}</a>
          {/each}
        </nav>
      {/if}
      <div class="title-line">
        <div class="words">
          <h1 tabindex="-1" class={{ name: isName }}>{title}</h1>
          {#if description}<p class="secondary"><Text content={description} /></p>{/if}
          {#if isReadOnly}<p class="secondary">You can look at this but not change it.</p>{/if}
        </div>
        {#if choice || actions.length > 0}
          <div class={['wide-buttons', { 'has-actions': actions.length > 0 }]}>
            {@render choice?.()}
            {#if isShort}
              {@render button(actions[0])}
              <Menu icon="more" aria-label="More actions" items={actions.slice(1)} />
            {:else}
              {#each otherActions as other (other.text)}{@render button(other)}{/each}
              {#if action}{@render button(action)}{/if}
            {/if}
          </div>
        {/if}
      </div>
    </div>
    {#if tabs.length > 0}
      <nav aria-label="Sections" class="tabs">
        {#each tabs as tab (tab.href)}
          <a class="quiet" href={tab.href} aria-current={tab.href === currentHref ? 'page' : undefined}>
            {tab.text}
            {#if tab.count !== undefined}<span class="caption">{tab.count.toLocaleString('en')}</span>{/if}
          </a>
        {/each}
      </nav>
    {/if}
  </div>
  {@render children()}
</main>

<style>
  .head {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .parents {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
  }

  .title-line {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px 24px;
  }

  .words {
    min-width: 0;
    max-width: 640px;
  }

  h1 {
    font: 600 var(--type-page-title) var(--font-text);
    letter-spacing: -0.01em;
    overflow-wrap: anywhere;
  }

  .name {
    font-family: var(--font-names);
    font-size: 1.25rem;
    letter-spacing: 0;
  }

  p {
    margin-top: 4px;
    text-wrap: pretty;
  }

  .tabs {
    display: flex;
    gap: 24px;
    overflow-x: auto;
    /* A shadow, so that the line of the current tab can lie on it. */
    box-shadow: inset 0 -1px var(--line);
  }

  .tabs a {
    padding: 8px 0 9px;
    border-bottom: 2px solid transparent;
    color: var(--text-secondary);
    white-space: nowrap;
  }

  .tabs a:focus-visible {
    outline-offset: -2px;
  }

  .tabs a[aria-current] {
    border-color: var(--text);
    color: var(--text);
    font-weight: 600;
  }

  .tabs .caption {
    font-weight: 400;
  }

  @media (width < 768px) {
    .has-actions {
      flex: 1 1 100%;
    }
  }
</style>
