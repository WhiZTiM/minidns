<!--
  The answers of a name in the order in which minidns tries them. The order decides who gets what, so a change of it
  is shown, by rows that move and a fill that fades, and is read out.
-->
<script lang="ts">
  import { tick } from 'svelte'
  import { prefersReducedMotion } from 'svelte/motion'
  import { flip } from 'svelte/animate'
  import type { KnownClients } from '../../dns/clients'
  import Button from '../../ui/Button.svelte'
  import Icon from '../../ui/Icon.svelte'
  import { isPhone } from '../../ui/isPhone'
  import Status from '../../ui/Status.svelte'
  import AnswerFields from './AnswerFields.svelte'
  import AnswerText from './AnswerText.svelte'
  import type { Check } from './check'
  import { describeClients, makeAnswer, makeOutcome, type DraftAnswer, type OtherRecord } from './draft'

  interface Props {
    answers: DraftAnswer[]
    others: OtherRecord[]
    known: KnownClients
    // What the server says about the answers.
    check?: Check
    isChecked: boolean
    openIds: number[]
  }
  let { answers = $bindable(), others, known, check, isChecked, openIds = $bindable() }: Props = $props()

  let list: HTMLElement
  let announcement = $state('')
  // A new answer takes its place by itself once, unless a person moves it first.
  let unplacedId: number | undefined
  let placedNote = $state<{ id: number; text: string }>()
  // Offered under the list, because a message of the page lies below the drawer.
  let removed = $state.raw<{ answer: DraftAnswer; place: number; title: string }>()

  const lastPlace = $derived(answers.length - 1)

  $effect(() => {
    const covered = check?.neverUsed.find(({ id }) => id === unplacedId)
    if (!covered) return
    unplacedId = undefined
    const place = findPlace(covered.coveredBy)
    const text = `Placed above ${getTitle(answers[place], place)}, which includes ${covered.address} too.`
    placedNote = { id: covered.id, text }
    move(findPlace(covered.id), place, text)
  })

  function findPlace(id: number) {
    return answers.findIndex((answer) => answer.id === id)
  }

  function getTitle(answer: DraftAnswer, place: number) {
    if (place === lastPlace) return place === 0 ? 'Everyone' : 'Everyone else'
    return describeClients(answer) || 'No clients yet'
  }

  function findRow(id: number) {
    return list.querySelector<HTMLElement>(`[data-answer="${id}"]`)!
  }

  async function move(from: number, to: number, words?: string) {
    if (to < 0 || to >= lastPlace || to === from) return
    const answer = answers[from]
    const focused = document.activeElement as HTMLElement
    const rest = answers.toSpliced(from, 1)
    answers = rest.toSpliced(to, 0, answer)
    announcement = words ?? `${getTitle(answer, to)}, now answer ${to + 1} of ${lastPlace}`
    await tick()
    // The browser takes the focus from an element that moves.
    focused.focus()
    findRow(answer.id).animate([{ background: 'var(--hover)' }, { background: 'transparent' }], 1200)
  }

  function moveByHand(from: number, to: number) {
    unplacedId = undefined
    placedNote = undefined
    move(from, to)
  }

  function moveWithKeys(event: KeyboardEvent, place: number) {
    if (!event.altKey || (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') || place === lastPlace) return
    event.preventDefault()
    event.stopPropagation()
    moveByHand(place, event.key === 'ArrowUp' ? place - 1 : place + 1)
  }

  function toggle(id: number) {
    if (openIds.includes(id)) openIds = openIds.filter((open) => open !== id)
    else openIds = isPhone.current ? [id] : [...openIds, id]
  }

  export async function add() {
    const answer = makeAnswer()
    answers = answers.toSpliced(lastPlace, 0, answer)
    unplacedId = answer.id
    toggle(answer.id)
    await tick()
    findRow(answer.id).querySelector('input')?.focus()
  }

  async function remove(place: number) {
    const answer = answers[place]
    removed = { answer, place, title: getTitle(answer, place) }
    announcement = `Removed the answer for ${removed.title}.`
    answers = answers.toSpliced(place, 1)
    await focusRow(answers[place].id)
  }

  async function undoRemoving() {
    const { answer, place } = removed!
    removed = undefined
    // The list may have changed since, also by becoming shorter.
    answers = answers.toSpliced(Math.min(place, lastPlace), 0, answer)
    await focusRow(answer.id)
  }

  async function focusRow(id: number) {
    await tick()
    findRow(id).querySelector('button')?.focus()
  }
</script>

{#snippet moveButtons(place: number, title: string)}
  <Button
    icon="up"
    look="borderless"
    aria-label="Move {title} up"
    aria-keyshortcuts="Alt+ArrowUp"
    disabled={place === 0}
    onclick={() => moveByHand(place, place - 1)}
  />
  <Button
    icon="down"
    look="borderless"
    aria-label="Move {title} down"
    aria-keyshortcuts="Alt+ArrowDown"
    disabled={place === lastPlace - 1}
    onclick={() => moveByHand(place, place + 1)}
  />
{/snippet}

<div>
  <!-- The role is written out because Safari drops it from a list without bullets. -->
  <!-- svelte-ignore a11y_no_redundant_roles -->
  <ol role="list" aria-label="Answers" bind:this={list}>
    {#each answers as answer, place (answer.id)}
      {const isLast = $derived(place === lastPlace)}
      {const title = $derived(getTitle(answer, place))}
      {const isOpen = $derived(openIds.includes(answer.id))}
      {const covered = $derived(check?.neverUsed.find(({ id }) => id === answer.id))}
      {const coveredPlace = $derived(covered ? findPlace(covered.coveredBy) : -1)}
      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <li
        data-answer={answer.id}
        onkeydowncapture={(event) => moveWithKeys(event, place)}
        animate:flip={{ duration: prefersReducedMotion.current ? 0 : 160 }}
      >
        <div class="line">
          <button type="button" class="toggle" aria-expanded={isOpen} onclick={() => toggle(answer.id)}>
            <span class={['chevron', { open: isOpen }]}><Icon name="right" size={14} /></span>
            <span class="number">{#if !isLast}<span class="visually-hidden">Answer </span>{place + 1}{/if}</span>
            <strong>{title}</strong>
            <span class="outcome"><AnswerText answer={makeOutcome(answer, [])} /></span>
          </button>
          {#if isLast}
            {#if place > 0}<span class="small caption only-wide">Always last</span>{/if}
          {:else if !isPhone.current}
            <div class="buttons">
              {@render moveButtons(place, title)}
              <Button icon="close" look="borderless" aria-label="Remove {title}" onclick={() => remove(place)} />
            </div>
          {/if}
        </div>
        {#if covered && coveredPlace >= 0 && coveredPlace < place}
          <div class="note row small">
            <Status kind="warn">
              Never used. Answer {coveredPlace + 1} ({getTitle(answers[coveredPlace], coveredPlace)}) already includes
              <code>{covered.address}</code>.
            </Status>
            <Button
              aria-label="Move above {coveredPlace + 1}, {getTitle(answers[coveredPlace], coveredPlace)}"
              onclick={() => moveByHand(place, coveredPlace)}
            >
              Move above {coveredPlace + 1}
            </Button>
          </div>
        {/if}
        {#if placedNote?.id === answer.id}<p class="note small secondary">{placedNote.text}</p>{/if}
        <!-- Kept while it is closed, so that nothing typed is lost. -->
        <div class="fields" hidden={!isOpen}>
          <AnswerFields
            bind:answer={answers[place]}
            {others}
            {isLast}
            {known}
            onlySource={check?.onlySource}
            ipv4Groups={check?.ipv4Only.filter(({ id }) => id === answer.id).map(({ group }) => group) ?? []}
            {isChecked}
          />
          {#if !isLast && isPhone.current}
            <div class="phone-buttons">
              {@render moveButtons(place, title)}
              <Button onclick={() => remove(place)}>Remove answer</Button>
            </div>
          {/if}
        </div>
      </li>
    {/each}
  </ol>
  {#if removed}
    <p class="removed small secondary">
      Removed the answer for {removed.title}. <Button look="link" onclick={undoRemoving}>Undo</Button>
    </p>
  {/if}
  <div class="add"><Button onclick={add}>Add an answer for other clients</Button></div>
  <div class="visually-hidden" role="status">{announcement}</div>
</div>

<style>
  ol {
    border-top: 1px solid var(--line-strong);
  }

  li {
    border-bottom: 1px solid var(--line);
  }

  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 2.75rem;
  }

  .toggle {
    flex: 1;
    min-width: 0;
    align-self: stretch;
    display: grid;
    grid-template-columns: 16px 14px 166px minmax(0, 1fr);
    align-items: center;
    gap: 2px 8px;
    padding: 6px 0;
    border: 0;
    background: transparent;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: pointer;
  }

  .chevron {
    display: flex;
  }

  .chevron.open {
    transform: rotate(90deg);
  }

  .number {
    color: var(--text-secondary);
    text-align: center;
    font-variant-numeric: tabular-nums;
  }

  .buttons {
    display: flex;
    gap: 4px;
  }

  .line > .caption {
    padding-right: 8px;
  }

  .note {
    padding: 0 0 12px 46px;
  }

  .note.row {
    gap: 8px 16px;
  }

  .fields {
    padding: 8px 0 20px 46px;
  }

  .removed,
  .add {
    margin-top: 12px;
  }

  @media (width < 768px) {
    .toggle {
      grid-template-columns: 16px 14px minmax(0, 1fr);
      gap: 0 8px;
      padding: 8px 0;
    }

    .chevron,
    .number {
      grid-row: 1 / 3;
    }

    .outcome {
      grid-column: 3;
      color: var(--text-secondary);
      font: 400 var(--type-small) var(--font-text);
    }

    .fields {
      padding-left: 0;
    }

    .phone-buttons {
      display: flex;
      gap: 8px;
      margin-top: 16px;
    }

    .phone-buttons > :global(:last-child) {
      margin-left: auto;
    }
  }
</style>
