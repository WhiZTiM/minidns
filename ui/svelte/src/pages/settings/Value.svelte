<script lang="ts">
  import type { Setting } from '../../api/settings'
  import { describeValue, isLiteral } from './values'

  let { value, setting }: { value: string; setting: Setting } = $props()
</script>

{#if isLiteral(value, setting)}<code>{value}</code>{:else}{describeValue(value, setting)}{/if}
