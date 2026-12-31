<!-- A page with a choice about all of it, as on the board query-log. -->
<script lang="ts">
  import Checkbox from '../src/ui/Checkbox.svelte'
  import Page from '../src/ui/Page.svelte'
  import Select from '../src/ui/Select.svelte'
  import TextField from '../src/ui/TextField.svelte'

  let node = $state('pi-1')
  let filter = $state('')
</script>

{#snippet choice()}
  <Select
    label="Node"
    isCompact
    bind:value={node}
    options={[
      { value: 'pi-1', text: 'On pi-1' },
      { value: 'pi-2', text: 'On pi-2' },
    ]}
  />
{/snippet}

<Page title="Query log" description="Every name a device asked for, and what minidns answered." {choice}>
  <div class="lines">
    <TextField
      label="Filter"
      isLabelHidden
      type="search"
      placeholder="Filter by client, name or result"
      bind:value={filter}
    />
    <Checkbox label="Show new queries as they arrive" checked />
  </div>
</Page>
