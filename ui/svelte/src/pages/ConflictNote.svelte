<!-- On an item that two nodes changed while disconnected. In its drawer it also says why it cannot be changed. -->
<script lang="ts">
  import { isAtLeast } from '../api/session'
  import { getFrame } from '../frame'
  import { isInModal } from '../ui/modalContext'
  import Status from '../ui/Status.svelte'

  let { noun }: { noun: 'name' | 'setting' } = $props()

  const isInDrawer = isInModal()
  const who = $derived(isAtLeast(getFrame().me, 'root') ? 'you choose' : 'root chooses')
</script>

<p class="small">
  <Status kind="warn">
    Two nodes changed this {noun} while disconnected.
    {#if isInDrawer}It cannot be changed until {who} which version to keep.{/if}
    <a href="/cluster/conflicts">Open conflicts</a>
  </Status>
</p>
