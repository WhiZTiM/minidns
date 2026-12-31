<script lang="ts">
  import type { Blocklist } from '../../api/blocklists'
  import { formatAge } from '../../format'
  import Section from '../../ui/Section.svelte'
  import Status from '../../ui/Status.svelte'

  // Those that could not be updated.
  let { lists }: { lists: Blocklist[] } = $props()
</script>

<Section title="Also needs attention" isQuiet>
  {#each lists as list (list.id)}
    <div class="problem">
      <Status kind="warn">
        The list {list.name}
        {list.updatedAt ? `was last updated ${formatAge(list.updatedAt)}.` : 'could not be fetched.'}
      </Status>
      <a href="/blocklists">Open blocklists</a>
    </div>
  {/each}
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
