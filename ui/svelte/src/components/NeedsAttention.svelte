<script lang="ts">
  import Mark from './Mark.svelte'
  import PageLink from './PageLink.svelte'

  // mock.ts has this problem only as a finished sentence in the old wording.
  const oldList = { name: 'Trackers', days: 9 }
</script>

<section>
  <h2 class="small-heading">Also needs attention</h2>
  <div class="problem">
    <span class="text">
      <Mark kind="warn" />
      <span>The list {oldList.name} was last updated {oldList.days} days ago.</span>
    </span>
    <PageLink class="link">Open blocklists</PageLink>
  </div>
</section>

<style>
  h2 {
    margin-bottom: 4px;
  }

  .problem,
  .text {
    display: flex;
    align-items: baseline;
  }

  .problem {
    justify-content: space-between;
    gap: 16px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }

  .text {
    gap: 8px;
  }
</style>
