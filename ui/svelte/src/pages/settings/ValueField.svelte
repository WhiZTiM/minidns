<script lang="ts">
  import type { Setting } from '../../api/settings'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    setting: Setting
    label: string
    value: string
    error?: string
  }
  let { setting, label, value = $bindable(), error }: Props = $props()
</script>

{#if setting.options}
  <RadioGroup {label} options={setting.options} bind:value {error} />
{:else}
  <TextField {label} isName autocomplete="off" bind:value hint={setting.example} {error} />
{/if}
