<script lang="ts">
  import { onMount } from 'svelte'
  import type { ClusterNode } from '../../api/cluster'
  import type { LookupQuestion, QueryType } from '../../api/lookup'
  import type { KnownClients } from '../../dns/clients'
  import Button from '../../ui/Button.svelte'
  import Combobox from '../../ui/Combobox.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import { isPhone } from '../../ui/isPhone'
  import Select from '../../ui/Select.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { queryTypes } from './types'

  interface Props {
    // What was asked last.
    question: LookupQuestion
    nodes: ClusterNode[]
    known?: KnownClients
    clientError?: string
    onLookUp: (question: LookupQuestion) => void
  }
  let { question, nodes, known, clientError, onLookUp }: Props = $props()

  const types: { value: QueryType | ''; text: string }[] = [
    { value: '', text: 'Addresses (A and AAAA)' },
    ...Object.entries(queryTypes).map(([value, text]) => ({ value: value as QueryType, text })),
  ]

  // What is typed, until another question is asked, also with Back or the search.
  let name = $derived(question.name)
  let client = $derived(question.client)
  let type = $derived<QueryType | ''>(question.type ?? '')
  let node = $derived(question.node!)
  let isChecked = $state(false)
  let form: HTMLFormElement

  const typedClient = $derived(client.trim().toLowerCase())
  const typeText = $derived(types.find((option) => option.value === type)!.text)
  const suggestions = $derived(
    [
      {
        title: 'Seen recently',
        suggestions: (known?.devices ?? [])
          .filter((device) => isFound(device.name, device.address))
          .map((device) => ({ id: device.address, text: device.name ?? '', name: device.address })),
      },
      {
        title: 'The first address of a group',
        suggestions: (known?.groups ?? [])
          .filter((group) => isFound(group.name))
          .map(({ name, prefixes }) => ({ id: prefixes[0].split('/')[0], text: name, detail: prefixes[0] })),
      },
    ].filter((group) => group.suggestions.length > 0),
  )

  // All of them, until the client of the last question is changed.
  function isFound(...texts: (string | undefined)[]) {
    return typedClient === question.client || texts.some((text) => text?.toLowerCase().includes(typedClient))
  }

  // Typing can start at once. Not on a phone, where the keyboard would cover the page.
  onMount(() => {
    const isUserElsewhere = document.activeElement?.matches('input')
    if (!question.name && !isPhone.current && !isUserElsewhere) form.querySelector('input')?.focus()
  })

  function submit(event: SubmitEvent) {
    event.preventDefault()
    isChecked = true
    if (!name.trim() || !typedClient) return
    onLookUp({ name: name.trim(), client: typedClient, type: type || undefined, node })
    isChecked = false
  }
</script>

<form bind:this={form} class="related" novalidate onsubmit={submit}>
  <div class="question">
    <div class="name">
      <TextField
        label="Name"
        isName
        autocomplete="off"
        placeholder="www.example.com"
        bind:value={name}
        error={isChecked && !name.trim() ? 'Type a name.' : undefined}
      />
    </div>
    <div class="field-row">
      <Combobox
        label="As client"
        isName
        bind:text={client}
        groups={suggestions}
        onChoose={(address) => (client = address)}
        error={isChecked && !typedClient ? 'Type an address.' : clientError}
      />
      <Button type="submit" look="primary">Look up</Button>
    </div>
  </div>
  <Disclosure title="More options" summary="{typeText}, asked on {node}">
    <div class="field-row">
      <Select label="Type" bind:value={type} options={types} />
      <Select label="Ask" bind:value={node} options={nodes.map(({ name }) => ({ value: name, text: name }))} />
    </div>
  </Disclosure>
</form>

<style>
  /* Short, so that the button is near the end of a typed name. */
  form {
    max-width: 680px;
  }

  .question {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
  }

  .name {
    flex: 1 1 320px;
    min-width: 0;
  }

  .question .field-row {
    flex: 0 1 300px;
    min-width: 0;
  }

  @media (width < 768px) {
    .question .field-row {
      flex: 1 1 100%;
    }
  }
</style>
