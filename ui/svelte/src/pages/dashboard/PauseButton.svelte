<!-- One button that stays in its place: it opens the drawer that pauses blocking, or resumes blocking. -->
<script lang="ts">
  import { blocking, resumeBlocking } from '../../pause.svelte'
  import Button from '../../ui/Button.svelte'

  let { onOpen }: { onOpen: () => void } = $props()

  const isPaused = $derived(blocking.pause !== null)
</script>

<span class="pause">
  <Button
    look={isPaused ? 'primary' : 'plain'}
    kind="accent"
    icon={isPaused ? 'play' : 'pause'}
    onclick={isPaused ? resumeBlocking : onOpen}
    aria-haspopup={isPaused ? undefined : 'dialog'}
  >
    {isPaused ? 'Resume ad blocking' : 'Pause ad blocking?'}
  </Button>
</span>

<style>
  .pause {
    display: flex;
    margin-left: auto;
  }

  @media (width < 768px) {
    .pause {
      flex: 1 1 100%;
    }

    .pause > :global(*) {
      flex: 1;
    }
  }
</style>
