<!-- What stands under the row of a setting: a conflict, and when it is open its value for all or for each node. -->
<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import SettingForm from './SettingForm.svelte'
  import SettingNodes from './SettingNodes.svelte'

  interface Props {
    setting: Setting
    isOpen: boolean
    onSaved: () => Promise<void>
    onClose: () => void
  }
  let { setting, isOpen, onSaved, onClose }: Props = $props()

  const frame = getFrame()

  const isLocked = $derived(isInConflict(frame.cluster, 'setting', setting.key))
</script>

<div class="below related">
  {#if isLocked}<ConflictNote noun="setting" />{/if}
  {#if isOpen && route.query.get('nodes') === setting.key && setting.nodeValues}
    <SettingNodes {setting} {isLocked} {onSaved} {onClose} />
  {:else if isOpen}
    <SettingForm {setting} {isLocked} typedValue={route.query.get('value') ?? undefined} {onSaved} {onClose} />
  {/if}
</div>

<style>
  .below {
    max-width: 560px;
  }
</style>
