<script lang="ts">
  import { ApiError, describeRefusal } from '../../api/api'
  import { getKnownClients } from '../../api/clients'
  import { getCluster } from '../../api/cluster'
  import { addFilter, removeFilter, type NewFilter } from '../../api/filters'
  import { load } from '../../api/load.svelte'
  import { lookUp } from '../../api/lookup'
  import { isAtLeast } from '../../api/session'
  import AllowOrBlockForm from '../../dns/AllowOrBlockForm.svelte'
  import { summarize } from '../../dns/queries'
  import QuerySteps from '../../dns/QuerySteps.svelte'
  import { getFrame } from '../../frame'
  import { getChoice, go, route, withQuery } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import { focusPageTitle } from '../../ui/focus'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import Section from '../../ui/Section.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import type { Save } from '../../ui/types'
  import Verdict from '../../ui/Verdict.svelte'
  import LookupForm from './LookupForm.svelte'
  import OtherAnswers from './OtherAnswers.svelte'
  import { queryTypes } from './types'

  const { me } = getFrame()
  const canChange = isAtLeast(me, 'editor')
  const cluster = load(getCluster)
  const known = load(getKnownClients)

  let isUpstreamAsked = $state(false)
  let save = $state<Save>()

  // Undefined until it is known whose answer it is: that of the client in the address, or of this device.
  const question = $derived.by(() => {
    const client = route.query.get('client') ?? me.device.address
    const asked = cluster.data?.nodes.find(({ name }) => name === route.query.get('node'))
    const node = asked?.name ?? cluster.data?.servedBy
    if (!node) return undefined
    return { name: route.query.get('name') ?? '', client, type: getChoice('type', queryTypes), node }
  })
  const answer = load(async () =>
    question?.name ? lookUp({ ...question, askUpstream: isUpstreamAsked }) : undefined,
  )
  const summary = $derived(answer.data && summarize(answer.data, true))

  // Another question is not sent upstream before somebody asks for it.
  $effect(() => {
    void question
    isUpstreamAsked = false
    save = undefined
  })

  function askUpstream() {
    isUpstreamAsked = true
    // The button goes when the answer comes.
    focusPageTitle()
  }

  async function allow(filter: NewFilter) {
    save = { kind: 'saving' }
    try {
      const { id, name, group } = await addFilter(filter)
      await answer.reload()
      focusPageTitle()
      const clients = group?.name ?? 'everyone'
      showToast({
        text: `Allowed ${name} for ${clients}. A device may remember the old answer for up to a minute.`,
        onUndo: () => undo(id),
      })
      save = undefined
    } catch (error) {
      save = describeRefusal(error).save
    }
  }

  async function undo(id: string) {
    try {
      await removeFilter(id)
      await answer.reload()
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
    }
  }
</script>

{#snippet edit()}
  {const { name, localName } = $derived(answer.data!)}
  <Button href="/local-dns/{localName!.zone}/names/{encodeURIComponent(name)}">Edit this name</Button>
{/snippet}
{#snippet ask()}<Button onclick={askUpstream}>Ask upstream now</Button>{/snippet}

<Page title="Lookup" description="What would a client get for a name?">
  {#if question && cluster.data}
    <LookupForm
      {question}
      nodes={cluster.data.nodes}
      known={known.data}
      clientError={answer.error?.fields.client}
      onLookUp={({ name, client, type, node }) =>
        go(withQuery('/lookup', { name, client, type, node: node === cluster.data?.servedBy ? undefined : node }))}
    />
  {/if}
  {#if answer.error}
    {#if !answer.error.fields.client}
      <EmptyState kind="failed" title="The lookup failed." action={{ text: 'Retry', onChoose: answer.reload }}>
        {answer.error.message}
      </EmptyState>
    {/if}
  {:else if answer.data && summary}
    {const { name, decidedBy, localName, upstream } = $derived(answer.data)}
    {const canAllow = $derived(canChange && decidedBy === 'blocklist')}
    <div class={{ columns: localName || canAllow }}>
      <div class="stack">
        <Verdict
          kind={summary.kind}
          title={summary.title}
          actions={localName ? canChange ? edit : undefined : upstream && !upstream.answer ? ask : undefined}
        >
          {summary.sentence}
        </Verdict>
        <Section title="How minidns decided" isQuiet><QuerySteps query={answer.data} /></Section>
      </div>
      {#if localName}
        <OtherAnswers answers={localName.answers} />
      {:else if canAllow}
        <Section title="Allow this name">
          {#key name}
            <AllowOrBlockForm decision="allow" {name} groups={known.data?.groups ?? []} {save} onDecide={allow} />
          {/key}
        </Section>
      {/if}
    </div>
  {:else if question?.name}
    <LoadingRows waitingFor={question.node} />
  {/if}
  <!-- Focus stays on the button, so the answer is announced. -->
  <p class="visually-hidden" role="status">{summary?.title}</p>
</Page>
