<script lang="ts">
  import TextField from '../ui/TextField.svelte'

  let { placeholder }: { placeholder: string } = $props()

  let text = $state('')
</script>

<TextField type="search" label="Search" isLabelHidden {placeholder} bind:value={text} />
