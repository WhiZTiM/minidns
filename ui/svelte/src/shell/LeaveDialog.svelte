<script lang="ts">
  import { discardChanges, leaving } from '../routing.svelte'
  import Dialog from '../ui/Dialog.svelte'
</script>

{#if leaving.question}
  <Dialog
    title="Discard your changes to {leaving.question.about}?"
    cancelText="Keep editing"
    onCancel={() => (leaving.question = undefined)}
    action={{ text: 'Discard changes', onChoose: discardChanges }}
    actionLook="plain"
  />
{/if}
