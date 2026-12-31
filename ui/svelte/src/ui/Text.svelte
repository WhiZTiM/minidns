<script lang="ts">
  import type { Content } from './types'

  let { content }: { content: Content } = $props()
</script>

{#if typeof content === 'string'}{content}{:else}{@render content()}{/if}
