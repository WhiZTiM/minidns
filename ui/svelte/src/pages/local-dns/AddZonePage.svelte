<script lang="ts">
  import { describeRefusal } from '../../api/api'
  import { isAtLeast } from '../../api/session'
  import { addZone, type Unlisted } from '../../api/zones'
  import { getFrame } from '../../frame'
  import { askBeforeLeaving, closeTo } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import type { Save } from '../../ui/types'
  import { getDomainError, readName } from './names'
  import ZoneFields from './ZoneFields.svelte'

  const canChange = isAtLeast(getFrame().me, 'editor')

  let typedName = $state('')
  let unlisted = $state<Unlisted | ''>('')
  let takenName = $state<string>()
  let isChecked = $state(false)
  let save = $state.raw<Save>()

  const name = $derived(readName(typedName))
  const nameError = $derived(name === takenName ? 'This zone exists already.' : getDomainError(name))

  askBeforeLeaving(() => typedName !== '' && save?.kind !== 'saved' && (name || 'the new zone'))

  async function submit() {
    isChecked = true
    if (nameError || !unlisted) {
      save = { kind: 'refused' }
      return
    }
    save = { kind: 'saving' }
    try {
      await addZone({ name, unlisted, ttl: 300 })
      save = { kind: 'saved' }
      closeTo(`/local-dns/${encodeURIComponent(name)}`)
      showToast({ text: `Added the zone ${name}.` })
    } catch (error) {
      const refusal = describeRefusal(error)
      if (refusal.fields.name) takenName = name
      save = refusal.save
    }
  }
</script>

{#snippet summary()}
  {#if nameError}
    <p class="secondary">Nothing can be saved until “Zone” is {name ? 'corrected' : 'filled in'}.</p>
  {:else if unlisted}
    <strong class="caption only-wide">What will be saved</strong>
    <p>
      <code>{name}</code> will be a zone. Names that you do not list in it will
      {unlisted === 'forward' ? 'be looked up as usual' : 'not exist'}.
    </p>
  {:else}
    <p class="secondary">Nothing can be saved until you choose what happens to a name that is not listed.</p>
  {/if}
{/snippet}

<Page
  title="Add zone"
  description="A zone is a domain whose names you list yourself."
  parents={[{ text: 'Local DNS', href: '/local-dns' }]}
>
  {#if !canChange}
    <EmptyState title="You cannot add a zone." action={{ text: 'Open Local DNS', href: '/local-dns' }}>
      Ask an administrator to make you an editor.
    </EmptyState>
  {:else}
    <Form submitText="Add zone" onSubmit={submit} onCancel={() => closeTo('/local-dns')} {save} {summary}>
      <ZoneFields bind:name={typedName} bind:unlisted nameError={isChecked ? nameError : undefined} {isChecked} />
    </Form>
  {/if}
</Page>
