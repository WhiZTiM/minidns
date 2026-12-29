<script lang="ts">
  import { Dialog } from 'bits-ui'
  import type { MockState } from '../mockRedesign'
  import Icon from './Icon.svelte'
  import SidebarContent from './SidebarContent.svelte'

  let { state }: { state: MockState } = $props()
</script>

<Dialog.Root>
  <Dialog.Trigger class="plain-button icon-button" aria-label="Menu"><Icon name="menu" size={20} /></Dialog.Trigger>
  <Dialog.Portal>
    <Dialog.Overlay class="scrim" />
    <Dialog.Content class="phone-menu" aria-label="Menu"><SidebarContent {state} /></Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  :global(.phone-menu) {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 10;
    display: flex;
    flex-direction: column;
    width: var(--sidebar-width);
    overflow-y: auto;
    border-right: 1px solid var(--line);
    background: var(--side);
  }
</style>
