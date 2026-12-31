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
  hint="minidns shows this code when it starts, in the window where you started it and in its log. Look for the line
    “Setup code”. It proves that this machine is yours."
  bind:value={setupCode.text}
  {error}
/>
