<script lang="ts">
  import Disclosure from '../../ui/Disclosure.svelte'

  let { address }: { address: string } = $props()
</script>

<Disclosure title="How to change the DNS server in a router" summary="">
  <ol class="lines small">
    <li>Open the settings page of your router, and look for “DHCP”, “LAN” or “Local network”.</li>
    <li>
      Type <code>{address}</code> as the DNS server. Leave a second one empty: devices would use it too, and then
      nothing is blocked.
    </li>
    <li>Save, and reconnect one device to the Wi-Fi.</li>
  </ol>
</Disclosure>

<style>
  ol {
    padding-left: 1.25rem;
    list-style: decimal;
  }
</style>
