<!-- What one answer gives, on one line. Other records, such as MX, have a line each. -->
<script lang="ts">
  import type { Answer } from '../../api/zones'

  let { answer }: { answer: Answer } = $props()

  const records = $derived(answer.records ?? {})
  const addresses = $derived([...(records.A ?? []), ...(records.AAAA ?? [])])
  const alias = $derived(records.CNAME?.[0])
  const others = $derived([
    ...(records.MX ?? []).map((value) => {
      const [priority, server] = value.split(' ')
      return { words: 'Mail goes to', value: server, type: `MX ${priority}` }
    }),
    ...(records.SRV ?? []).map((value) => {
      const [, , port, server] = value.split(' ')
      return { words: 'Service at', value: `${server}:${port}`, type: 'SRV' }
    }),
    ...(records.TXT ?? []).map((value) => ({ words: 'Text', value: `"${value}"`, type: 'TXT' })),
  ])
</script>

{#if answer.action === 'nxdomain'}Name does not exist
{:else if answer.action === 'nodata'}Empty answer
{:else if answer.action === 'forward'}The public answer
{:else if alias}Alias of <code>{alias}</code>
{:else}
  {#each addresses as address, index (address)}{#if index > 0},{' '}{/if}<code>{address}</code>{/each}
  {#each others as other (`${other.type} ${other.value}`)}
    <span class="other">{other.words} <code>{other.value}</code> <span class="secondary">{other.type}</span></span>
  {:else}
    {#if addresses.length === 0}<span class="secondary">No address yet</span>{/if}
  {/each}
{/if}

<style>
  .other {
    display: block;
  }
</style>
