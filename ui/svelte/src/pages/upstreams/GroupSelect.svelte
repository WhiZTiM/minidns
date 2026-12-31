<script lang="ts">
  import type { Upstreams } from '../../api/upstreams'
  import Select from '../../ui/Select.svelte'
  import { summarizeResolvers } from './describe'

  let { upstreams, groupId = $bindable() }: { upstreams: Upstreams; groupId: string } = $props()

  // A group without a resolver could not answer.
  const groups = $derived(upstreams.groups.filter((group) => group.resolvers.length > 0))
  const chosen = $derived(groups.filter((group) => group.id === groupId))
</script>

<Select
  label="Go to the group"
  options={groups.map(({ id, name }) => ({ value: id, text: name }))}
  bind:value={groupId}
  hint={chosen.length > 0 ? summarizeResolvers(chosen).title : undefined}
/>
