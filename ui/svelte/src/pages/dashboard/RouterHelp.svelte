<script lang="ts">
  import Disclosure from '../../ui/Disclosure.svelte'

  let { address }: { address: string } = $props()
</script>

<Disclosure title="How to change the DNS server in a router" summary="">
  <ol class="lines small">
    <li>
      Open the settings page of your router, and look for the DNS server. It is often under “Local network”, which may
      be called “LAN” or “DHCP”.
    </li>
    <li>
      Type <code>{address}</code> as the DNS server. Leave a second one empty: devices would use it too, and then
      nothing is blocked.
    </li>
    <li>Save, and reconnect one device to the Wi-Fi.</li>
  </ol>
  <p class="small secondary">
    You cannot change the router, or want to try it first? Type <code>{address}</code> as the DNS server in the Wi-Fi
    settings of one device. Then only that device uses minidns.
  </p>
</Disclosure>

<style>
  ol {
    margin-bottom: 12px;
    padding-left: 1.25rem;
    list-style: decimal;
  }
</style>
