<!-- Why a query got its answer, and the form that changes it. The dashboard and the query log use it. -->
<script lang="ts">
  import type { ComponentProps } from 'svelte'
  import { readSavedChoice, saveChoice } from '../savedChoice'
  import Button from '../ui/Button.svelte'
  import Disclosure from '../ui/Disclosure.svelte'
  import Drawer from '../ui/Drawer.svelte'
  import Section from '../ui/Section.svelte'
  import type { Save } from '../ui/types'
  import Verdict from '../ui/Verdict.svelte'
  import AllowOrBlockForm from './AllowOrBlockForm.svelte'
  import { getDecidingStep, summarize, type ExplainedQuery } from './queries'
  import QuerySteps from './QuerySteps.svelte'

  interface Props {
    // After a decision, what minidns does now.
    query: ExplainedQuery
    // Where and when it was asked: "at 13:58:07 on pi-1". Without it the drawer says what happens now.
    asked?: string
    groups: { id: string; name: string }[]
    save?: Save
    // Left out for a person who may not decide.
    onDecide?: ComponentProps<typeof AllowOrBlockForm>['onDecide']
    onUndo: () => void
    onClose: () => void
  }
  let { query, asked, groups, save, onDecide, onUndo, onClose }: Props = $props()

  const storageKey = 'query-steps'

  let areStepsOpen = $state(readSavedChoice(storageKey) === 'open')
  let answer: HTMLElement

  const summary = $derived(summarize(query, !asked))
  const isDecided = $derived(save?.kind === 'saved')
  const decision = $derived(summary.kind === 'blocked' ? 'allow' : 'block')

  $effect(() => saveChoice(storageKey, areStepsOpen ? 'open' : 'closed'))

  // The button that was pressed is gone then.
  let wasDecided = false
  $effect(() => {
    if (isDecided !== wasDecided) answer.focus()
    wasDecided = isDecided
  })
</script>

{#snippet undo()}<Button onclick={onUndo}>Undo</Button>{/snippet}

<Drawer kicker="Why?" title={query.name} isName {onClose}>
  <div tabindex="-1" bind:this={answer}>
    {#if isDecided}
      <Verdict
        kind="ok"
        title={query.byHand?.decision === 'block' ? 'Blocked now.' : 'Allowed now.'}
        actions={undo}
      >
        A device may remember the old answer for up to a minute.
      </Verdict>
    {:else}
      <Verdict kind={summary.kind} title={summary.title}>{summary.sentence}</Verdict>
    {/if}
  </div>
  <Disclosure
    title={isDecided ? 'What minidns does now' : 'How minidns decided'}
    summary="Step {getDecidingStep(query)} of 5"
    bind:isOpen={areStepsOpen}
  >
    <QuerySteps {query} />
  </Disclosure>
  {#if onDecide && !isDecided && query.decidedBy !== 'local name'}
    <Section title={decision === 'allow' ? 'Allow this name' : 'Block this name'}>
      <AllowOrBlockForm {decision} name={query.name} {groups} {save} {onDecide} />
    </Section>
  {/if}
  <div class="end related">
    <p class="small secondary">
      {#if isDecided}
        The names that you decided by hand are under <a href="/allowed-names">Allowed and blocked</a>.
      {:else if asked}
        This is what happened {asked}. The settings may have changed since.
      {/if}
    </p>
    <div class="wide-buttons">
      <Button href="/lookup?name={encodeURIComponent(query.name)}&client={query.client.address}">
        Check what happens now
      </Button>
    </div>
  </div>
</Drawer>

<style>
  .end {
    margin-top: auto;
    text-wrap: pretty;
  }
</style>
