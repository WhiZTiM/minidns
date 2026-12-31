<script lang="ts">
  import TextField from '../../ui/TextField.svelte'
  import { setupCode } from './setupCode.svelte'

  let { error }: { error?: string } = $props()
</script>

<TextField
  label="Setup code"
  isName
  autocomplete="off"
  placeholder="XXXX-XXXX"
  hint="minidns printed this code when it started. Look for the line “Setup code” in its log or on its console. It shows
    that this machine is yours."
  bind:value={setupCode.text}
  {error}
/>
