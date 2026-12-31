<!-- What one answer gives. The addresses share a line, and each other record has its own. -->
<script lang="ts">
  import type { Answer } from '../../api/zones'
  import AnswerLineText from './AnswerLineText.svelte'
  import { getAnswerLines } from './answerLines'

  let { answer }: { answer: Answer } = $props()
</script>

{#each getAnswerLines(answer) as line, index (index)}
  <span class={{ next: index > 0 }}><AnswerLineText {line} /></span>
{/each}

<style>
  .next {
    display: block;
  }
</style>
