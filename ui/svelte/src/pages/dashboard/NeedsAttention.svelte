<script lang="ts">
  import { pages } from '../../pageLinks'
  import Section from '../../ui/Section.svelte'
  import Status from '../../ui/Status.svelte'

  const oldList = { name: 'Trackers', days: 9 }
</script>

<Section title="Also needs attention" isQuiet>
  <div class="problem">
    <Status kind="warn">The list {oldList.name} was last updated {oldList.days} days ago.</Status>
    <a href={pages.blocklists}>Open blocklists</a>
  </div>
</Section>

<style>
  .problem {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 16px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }

  a {
    flex: none;
  }
</style>
