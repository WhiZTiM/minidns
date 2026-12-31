<script lang="ts">
  import { untrack } from 'svelte'
  import { findPage } from './routes'
  import { followLink, route } from './routing.svelte'
  import LeaveDialog from './shell/LeaveDialog.svelte'
  import Shell from './shell/Shell.svelte'
  import { focusPageTitle } from './ui/focus'
  import { toasts } from './ui/showToast.svelte'
  import Toasts from './ui/Toasts.svelte'

  const shown = $derived(findPage(route.path))
  const Page = $derived(shown.page)

  let lastPage = untrack(() => Page)
  let hasMoved = false

  // As when a browser opens a page. After Back the old place is restored after this. What "Undo" would change is not in
  // sight any more.
  $effect(() => {
    if (Page === lastPage) return
    lastPage = Page
    hasMoved = true
    scrollTo(0, 0)
    if (toasts.shown?.onUndo) toasts.shown = undefined
    focusPageTitle()
  })

  // After setup the frame has to load first.
  function focusLateTitle() {
    if (hasMoved) focusPageTitle()
  }
</script>

<svelte:document onclick={followLink} />

{#if shown.hasOwnFrame}
  <Page {...shown.params} />
{:else}
  <Shell onReady={focusLateTitle}><Page {...shown.params} /></Shell>
{/if}
<Toasts />
<LeaveDialog />
