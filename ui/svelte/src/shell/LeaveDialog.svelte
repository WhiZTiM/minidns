<script lang="ts">
  import { discardChanges, leaving } from '../routing.svelte'
  import Dialog from '../ui/Dialog.svelte'
</script>

{#if leaving.question}
  {const about = $derived(leaving.question.about)}
  <Dialog
    title={about === true ? 'Discard your changes?' : `Discard your changes to ${about}?`}
    cancelText="Keep editing"
    onCancel={() => (leaving.question = undefined)}
    action={{ text: 'Discard changes', kind: 'danger', onChoose: discardChanges }}
    actionLook="plain"
  />
{/if}
