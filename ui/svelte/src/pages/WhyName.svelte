<!-- The drawer "Why?" of the dashboard and the query log, with what it reads and writes. -->
<script lang="ts">
  import { describeRefusal } from '../api/api'
  import { getKnownClients } from '../api/clients'
  import { addFilter, removeFilter, type NewFilter } from '../api/filters'
  import { load } from '../api/load.svelte'
  import { lookUp } from '../api/lookup'
  import { isAtLeast } from '../api/session'
  import type { ExplainedQuery } from '../dns/queries'
  import WhyDrawer from '../dns/WhyDrawer.svelte'
  import { getFrame } from '../frame'
  import Drawer from '../ui/Drawer.svelte'
  import EmptyState from '../ui/EmptyState.svelte'
  import { showToast } from '../ui/showToast.svelte'
  import type { Save } from '../ui/types'

  interface Props {
    name: string
    // An address.
    client: string
    // What was recorded with the query. Without it the drawer shows what minidns does now.
    recorded?: ExplainedQuery
    // Where and when it was asked: "at 13:58:07 on pi-1".
    asked?: string
    onClose: () => void
  }
  let { name, client, recorded, asked, onClose }: Props = $props()

  const { me } = getFrame()
  const canDecide = isAtLeast(me, 'editor')
  const known = load(getKnownClients)
  const now = load(() => lookUp({ name, client }))
  let save = $state<Save>()
  let decidedId: string

  const error = $derived(now.error ?? known.error)
  const query = $derived(save?.kind === 'saved' ? now.data : (recorded ?? now.data))

  function retry() {
    now.reload()
    known.reload()
  }

  async function decide(filter: NewFilter) {
    save = { kind: 'saving' }
    try {
      decidedId = (await addFilter(filter)).id
      await now.reload()
      save = { kind: 'saved' }
    } catch (error) {
      save = describeRefusal(error).save
    }
  }

  async function undo() {
    try {
      await removeFilter(decidedId)
      await now.reload()
      save = undefined
    } catch (error) {
      showToast({ text: describeRefusal(error).save.text! })
    }
  }
</script>

{#if query && known.data}
  <WhyDrawer
    {query}
    {asked}
    groups={known.data.groups}
    {save}
    onDecide={canDecide ? decide : undefined}
    onUndo={undo}
    {onClose}
  />
{:else if error}
  <Drawer kicker="Why?" title={name} isName {onClose}>
    <EmptyState kind="failed" title="This could not be loaded." action={{ text: 'Retry', onChoose: retry }}>
      {error.message}
    </EmptyState>
  </Drawer>
{/if}
