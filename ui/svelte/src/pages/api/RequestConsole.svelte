<!--
  Sends a real request. The browser adds the session of the person who is signed in. Once there is signing in, a write
  also needs X-CSRF-Token.
-->
<script lang="ts">
  import { onDestroy, tick, untrack } from 'svelte'
  import Button from '../../ui/Button.svelte'
  import CopyText from '../../ui/CopyText.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import FieldFrame from '../../ui/FieldFrame.svelte'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import type { Description, Parameter } from './description'
  import { getParameterKey, type ListedOperation, type RequestBody } from './operations'
  import { bodyField, keyHeader, makeKey, prepareRequest, sendRequest, type Answer } from './request'
  import { flatten } from './schema'

  interface Props {
    description: Description
    operation: ListedOperation
    parameters: Parameter[]
    body?: RequestBody
    // What the body starts with.
    example: unknown
  }
  let { description, operation, parameters, body, example }: Props = $props()

  const id = $props.id()
  const isWrite = $derived(operation.method !== 'GET')

  let form: HTMLFormElement
  // The key that this page made. One that a person typed is not replaced.
  let madeKey = makeKey()
  // Another operation has another drawer, so these start only once.
  let values = $state(
    untrack(() => Object.fromEntries(parameters.map((parameter) => [getParameterKey(parameter), start(parameter)]))),
  )
  let bodyText = $state(untrack(() => (body ? JSON.stringify(example ?? null, null, 2) : '')))
  let problems = $state<Record<string, string>>({})
  let isSending = $state(false)
  let isAsking = $state(false)
  let answer = $state.raw<Answer>()

  const stop = new AbortController()
  onDestroy(() => stop.abort())

  function start(parameter: Parameter) {
    if (parameter.name === keyHeader) return madeKey
    return parameter.example === undefined ? '' : String(parameter.example)
  }

  function getChoices(parameter: Parameter) {
    const schema = flatten(description, parameter.schema ?? {})
    const choices = schema.type === 'boolean' ? [true, false] : schema.enum
    if (!choices) return undefined
    const options = choices.map((choice) => ({ value: String(choice), text: String(choice) }))
    return [{ value: '', text: 'Not set' }, ...options]
  }

  function getDefault(parameter: Parameter) {
    const { default: value } = flatten(description, parameter.schema ?? {})
    return value === undefined ? undefined : String(value)
  }

  function prepare() {
    const draftBody = body && { text: bodyText, isRequired: body.isRequired }
    return prepareRequest({ description, operation, parameters, values, body: draftBody })
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (isSending) return
    problems = prepare().problems
    if (Object.keys(problems).length > 0) {
      await tick()
      form.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
    } else if (operation.method === 'DELETE') {
      isAsking = true
    } else {
      await send()
    }
  }

  async function send() {
    isAsking = false
    isSending = true
    const { url, init } = prepare()
    answer = await sendRequest(url, { ...init, signal: stop.signal })
    isSending = false
    // The same request again would be the same write, unless it did not get through.
    const isDone = answer.status !== undefined && answer.status < 500 && answer.status !== 429
    const field = `header ${keyHeader}`
    if (isDone && values[field] === madeKey) {
      madeKey = makeKey()
      values[field] = madeKey
    }
  }
</script>

<div class="stack">
  <form class="related" novalidate onsubmit={submit} bind:this={form}>
    {#each parameters as parameter (getParameterKey(parameter))}
      {const key = $derived(getParameterKey(parameter))}
      {const options = $derived(getChoices(parameter))}
      {#if options}
        <Select label={parameter.name} {options} bind:value={values[key]} error={problems[key]} />
      {:else}
        <TextField
          label={parameter.name}
          isName
          autocomplete="off"
          placeholder={getDefault(parameter)}
          bind:value={values[key]}
          error={problems[key]}
        />
      {/if}
    {/each}
    {#if body}
      <FieldFrame id="{id}-body" label="Body" error={problems[bodyField]}>
        {#snippet control(attributes)}
          <textarea {...attributes} rows="12" spellcheck="false" autocapitalize="none" bind:value={bodyText}></textarea>
        {/snippet}
      </FieldFrame>
    {/if}
    <div class="row">
      <Button type="submit" disabled={isSending}>Send request</Button>
      {#if isWrite}<span class="small secondary">This can change what the server does.</span>{/if}
    </div>
  </form>
  <div class="related" role="status">
    {#if isSending}
      <p class="secondary">Waiting for the answer…</p>
    {:else if answer}
      <Status kind={answer.isGood ? 'ok' : 'bad'}><strong>{answer.title}</strong></Status>
    {/if}
  </div>
  {#if answer && !isSending}
    <div class="related code">
      {#if answer.headers}<CopyText label="Headers" text={answer.headers} />{/if}
      {#if answer.text}
        <CopyText label={answer.isCut ? 'Start of the answer. It is too long to show.' : 'Answer'} text={answer.text} />
      {/if}
    </div>
  {/if}
</div>

{#if isAsking}
  <Dialog
    title="Send this DELETE request?"
    action={{ text: 'Send request', kind: 'danger', onChoose: send }}
    onCancel={() => (isAsking = false)}
  >
    <p>It goes to this server and is not a test. There is no Undo here.</p>
  </Dialog>
{/if}

<style>
  textarea {
    flex: 1;
    min-width: 0;
    padding: 8px 10px;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    color: inherit;
    font: 400 var(--type-small) var(--font-names);
    resize: vertical;
  }

  .code :global(code) {
    white-space: pre-wrap;
  }

  /* Out of the column, but still there for a screen reader to notice a change. */
  [role='status']:empty {
    position: absolute;
  }
</style>
