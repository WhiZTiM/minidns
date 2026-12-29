<script lang="ts">
  import { servedBy } from '../mockRedesign'
  import Icon from './Icon.svelte'
  import PageLink from './PageLink.svelte'

  let isCopied = $state(false)

  async function copyAddress() {
    await navigator.clipboard.writeText(servedBy.address)
    isCopied = true
  }
</script>

<div class="address">
  <code>{servedBy.address}</code>
  <button class="button" type="button" onclick={copyAddress}>
    <Icon name="copy" size={14} />{isCopied ? 'Copied' : 'Copy address'}
  </button>
</div>
<p class="small"><PageLink class="link">How to change the DNS server in a router</PageLink></p>

<style>
  .address {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
    margin-top: 16px;
  }

  code {
    font-family: var(--font-names);
    font-size: var(--setup-address-size);
    line-height: var(--setup-address-line);
    font-weight: 600;
  }

  p {
    margin-top: 16px;
  }
</style>
