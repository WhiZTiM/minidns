<!-- The form that adds a list, or gives one that cannot be fetched another address. -->
<script lang="ts">
  import { addBlocklist, updateBlocklist, type Blocklist } from '../../api/blocklists'
  import { askBeforeLeaving, closeTo } from '../../routing.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import BlocklistFields from './BlocklistFields.svelte'
  import { makeBlocklistForm } from './blocklistForm'

  let { list }: { list?: Blocklist } = $props()

  // svelte-ignore state_referenced_locally
  const form = makeBlocklistForm(list)
  const kindText = $derived(form.values.kind === 'block' ? 'are blocked' : 'are allowed')
  const addressError = $derived.by(() => {
    if (form.errors.address) return form.errors.address
    // Said until something else is typed.
    if (!list?.problem || form.values.address !== list.address) return undefined
    if (list.problem.kind === 'web page') {
      const cause = 'This address leads to a web page, not to a list of names.'
      return `${cause} Use the address of the text file itself. It often ends in .txt.`
    }
    return list.problem.kind === 'not found' ? 'This address cannot be found.' : undefined
  })

  askBeforeLeaving(() => form.hasChanges && (list?.name ?? 'the new list'))

  async function save() {
    let id = list?.id
    const isSaved = await form.send(async (settings) => {
      if (id) await updateBlocklist(id, settings)
      else id = (await addBlocklist(settings)).id
    })
    if (isSaved) closeTo(`/blocklists/${id}`)
  }
</script>

<Form
  submitText={list ? 'Save and fetch again' : 'Add list'}
  save={form.save}
  onSubmit={save}
  onCancel={() => closeTo(list ? `/blocklists/${list.id}` : '/blocklists')}
>
  <TextField
    label="Address of the list"
    type="url"
    isName
    placeholder="https://lists.example.org/ads.txt"
    hint="A web address that starts with https://. The list is a text file with one name on each line."
    bind:value={form.values.address}
    error={addressError}
  />
  <BlocklistFields
    bind:settings={form.values}
    bind:hasUnchosenText={form.hasUnchosenText}
    errors={form.errors}
    nameHint="The query log shows this name when the list blocks something."
  />
  <Disclosure title="More options" summary="Names on this list {kindText}">
    <RadioGroup
      label="Names on this list"
      bind:value={form.values.kind}
      options={[
        { value: 'block', text: 'Are blocked' },
        { value: 'allow', text: 'Are allowed', hint: 'They are answered even when another list blocks them.' },
      ]}
    />
  </Disclosure>
</Form>
