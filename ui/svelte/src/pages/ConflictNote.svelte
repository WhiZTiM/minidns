<!-- On an item that two nodes changed while disconnected: why it cannot be changed, and where that is settled. -->
<script lang="ts">
  import { isAtLeast } from '../api/session'
  import { getFrame } from '../frame'
  import Status from '../ui/Status.svelte'

  let { noun }: { noun: 'name' | 'setting' } = $props()

  const who = $derived(isAtLeast(getFrame().me, 'root') ? 'you choose' : 'root chooses')
</script>

<p class="small">
  <Status kind="warn">
    Two nodes changed this {noun} while disconnected. It cannot be changed until {who} which version to keep.
    <a href="/cluster/conflicts">Open conflicts</a>
  </Status>
</p>
