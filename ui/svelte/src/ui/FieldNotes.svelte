<!-- The error and the hint under a field. FieldFrame and RadioGroup use it. -->
<script lang="ts" module>
  export function describeField(id: string, error: Content | undefined, hint: Content | undefined) {
    return [error && `${id}-error`, hint && `${id}-hint`].filter(Boolean).join(' ') || undefined
  }
</script>

<script lang="ts">
  import Status from './Status.svelte'
  import Text from './Text.svelte'
  import type { Content } from './types'

  let { id, error, hint }: { id: string; error?: Content; hint?: Content } = $props()
</script>

{#if error}
  <p id="{id}-error" class="small"><Status kind="bad"><strong><Text content={error} /></strong></Status></p>
{/if}
{#if hint}<p id="{id}-hint" class="small secondary"><Text content={hint} /></p>{/if}
