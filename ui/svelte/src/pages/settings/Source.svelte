<!-- Where a value comes from. On a phone it also says that a node differs, as that column is one tap away there. -->
<script lang="ts">
  import type { Setting } from '../../api/settings'
  import { describeNodes, describeSource } from './values'

  let { setting, isAlone }: { setting: Setting; isAlone: boolean } = $props()

  const difference = $derived(describeNodes(setting))
</script>

<span class={{ secondary: setting.value === undefined }}>
  {describeSource(setting, isAlone)}{#if difference}<span class="only-phone">, {difference}</span>{/if}
</span>
