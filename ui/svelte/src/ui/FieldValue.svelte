<!-- What a field shows instead of its control when a person may not change it. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Text from './Text.svelte'
  import type { Content } from './types'

  let { label, isLabelHidden, children }: { label: Content; isLabelHidden?: boolean; children: Snippet } = $props()
</script>

<dl>
  <dt class={{ 'visually-hidden': isLabelHidden }}><Text content={label} /></dt>
  <dd>{@render children()}</dd>
</dl>

<style>
  dl {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  dt {
    font: 600 var(--type-small) var(--font-text);
  }

  dd {
    overflow-wrap: anywhere;
  }
</style>
