<script lang="ts">
  import type { AnswerLine } from './answerLines'

  let { line }: { line: AnswerLine } = $props()
</script>

{line.words}
{#each line.values as value, index (index)}{#if index > 0},{' '}{/if}<code>{value}</code>{/each}
{#if line.type}<span class="secondary">{line.type}</span>{/if}
