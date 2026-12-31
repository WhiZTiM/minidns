<!--
  The Markdown that the description uses: paragraphs, lists with "-", `code` and **bold**, also `code` in **bold**. The
  rest is shown as it is written, and HTML is never more than text.
-->
<script lang="ts">
  let { text }: { text: string } = $props()

  const blocks = $derived(text.trim().split(/\n\s*\n/))

  // Every second part is one that was marked.
  function split(line: string) {
    return line.split(/(`[^`]+`|\*\*[^*]+\*\*)/)
  }
</script>

{#snippet inline(line: string)}
  {#each split(line) as part, index}
    {#if index % 2 === 0}{part}
    {:else if part.startsWith('`')}<code>{part.slice(1, -1)}</code>
    {:else}<strong>{@render inline(part.slice(2, -2))}</strong>{/if}
  {/each}
{/snippet}

{#each blocks as block}
  {#if block.startsWith('- ')}
    <ul>{#each block.slice(2).split(/\n- /) as item}<li>{@render inline(item)}</li>{/each}</ul>
  {:else}
    <p>{@render inline(block)}</p>
  {/if}
{/each}

<style>
  ul {
    padding-left: 20px;
    list-style: disc;
  }
</style>
