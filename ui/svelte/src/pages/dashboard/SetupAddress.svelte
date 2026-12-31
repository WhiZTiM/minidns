<script lang="ts">
  import Button from '../../ui/Button.svelte'
  import { copyFrom } from '../../ui/copyFrom'

  let { address }: { address: string } = $props()

  let shown: HTMLElement
  let buttonText = $state('Copy address')

  async function copy() {
    buttonText = (await copyFrom(shown)) ? 'Copied' : 'Selected. Copy it with the keyboard.'
  }
</script>

<div class="related">
  <div class="address">
    <code bind:this={shown}>{address}</code>
    <Button icon="copy" onclick={copy}>{buttonText}</Button>
  </div>
  <p class="small"><a href="/settings">How to change the DNS server in a router</a></p>
</div>

<style>
  .address {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
  }

  code {
    font: 600 1.25rem / 1.75rem var(--font-names);
  }

  @media (width < 768px) {
    code {
      font-size: 1.125rem;
    }
  }
</style>
