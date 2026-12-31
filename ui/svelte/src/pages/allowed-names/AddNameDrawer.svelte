<script lang="ts">
  import { describeRefusal } from '../../api/api'
  import { getKnownClients } from '../../api/clients'
  import { addFilter, type Filter, type NewFilter } from '../../api/filters'
  import { load } from '../../api/load.svelte'
  import AllowOrBlockForm from '../../dns/AllowOrBlockForm.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import type { Save } from '../../ui/types'

  interface Props {
    action: Filter['action']
    onAdded: (filter: Filter) => void
    onClose: () => void
  }
  let { action, onAdded, onClose }: Props = $props()

  const known = load(getKnownClients)
  let typedName = $state('')
  let save = $state<Save>()
  let nameError = $state<string>()

  async function add(filter: NewFilter) {
    save = { kind: 'saving' }
    nameError = undefined
    try {
      const added = await addFilter(filter)
      save = { kind: 'saved' }
      onAdded(added)
    } catch (error) {
      const refusal = describeRefusal(error)
      save = refusal.save
      nameError = refusal.fields.name
    }
  }
</script>

<Drawer
  title={action === 'allow' ? 'Allow a name' : 'Block a name'}
  hasChanges={typedName !== '' && save?.kind !== 'saved'}
  {onClose}
>
  <AllowOrBlockForm
    decision={action}
    bind:typedName
    groups={known.data?.groups ?? []}
    {save}
    {nameError}
    onDecide={add}
  />
  <p class="small secondary">
    {#if action === 'allow'}
      Not sure which name is blocked? The <a href="/query-log?result=blocked">query log</a> shows what a device asked
      for, and <a href="/lookup">Lookup</a> shows what it would get now.
    {:else}
      To block many names at once, <a href="/blocklists/add">add a blocklist</a>.
    {/if}
  </p>
</Drawer>

<style>
  p {
    margin-top: auto;
    text-wrap: pretty;
  }
</style>
