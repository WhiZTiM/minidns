<!-- What opens under the row of a setting: its value for all nodes, or the value on each node. -->
<script lang="ts">
  import type { Setting } from '../../api/settings'
  import { route } from '../../routing.svelte'
  import SettingForm from './SettingForm.svelte'
  import SettingNodes from './SettingNodes.svelte'

  interface Props {
    setting: Setting
    onSaved: () => Promise<void>
    onClose: () => void
  }
  let { setting, onSaved, onClose }: Props = $props()
</script>

<div class="below">
  {#if route.query.get('nodes') === setting.key && setting.nodeValues}
    <SettingNodes {setting} {onSaved} {onClose} />
  {:else}
    <SettingForm {setting} typedValue={route.query.get('value') ?? undefined} {onSaved} {onClose} />
  {/if}
</div>

<style>
  .below {
    max-width: 560px;
  }
</style>
