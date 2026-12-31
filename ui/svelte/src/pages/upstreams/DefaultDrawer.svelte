<!-- Where the names go that no rule sends elsewhere. -->
<script lang="ts">
  import { setDefaultGroup, type Upstreams } from '../../api/upstreams'
  import { FormState } from '../../formState.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import GroupSelect from './GroupSelect.svelte'

  interface Props {
    upstreams: Upstreams
    isReadOnly: boolean
    onChanged: () => void
    onClose: () => void
  }
  let { upstreams, isReadOnly, onChanged, onClose }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = new FormState({ groupId: upstreams.defaultId })

  async function save() {
    if (!form.hasChanges) return onClose()
    if (await form.send(({ groupId }) => setDefaultGroup(groupId))) onChanged()
  }
</script>

<Drawer title="When no rule fits" hasChanges={form.hasChanges} {onClose}>
  <Form submitText="Save" save={form.save} {isReadOnly} onSubmit={save} onCancel={onClose}>
    <p class="secondary">Every name that no routing rule sends elsewhere goes to this group.</p>
    <GroupSelect {upstreams} bind:groupId={form.values.groupId} />
  </Form>
</Drawer>
