<script lang="ts">
  import type { Snippet } from 'svelte'
  import { describeRefusal } from '../api/api'
  import Dialog from '../ui/Dialog.svelte'

  interface Props {
    title: string
    // "Delete list"
    actionText: string
    onDelete: () => Promise<unknown>
    onDeleted: () => void
    onCancel: () => void
    // The button waits until this is typed.
    nameToType?: string
    // What follows from it.
    children: Snippet
  }
  let { title, actionText, onDelete, onDeleted, onCancel, nameToType, children }: Props = $props()

  let error = $state<string>()

  async function remove() {
    try {
      await onDelete()
    } catch (refused) {
      error = describeRefusal(refused).save.text
      return
    }
    // The dialog gives the focus back first.
    onCancel()
    onDeleted()
  }
</script>

<Dialog
  {title}
  action={{ text: actionText, kind: 'danger', onChoose: remove }}
  {error}
  {nameToType}
  {onCancel}
  {children}
/>
