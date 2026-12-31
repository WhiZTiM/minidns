<!-- The order in which the resolvers of a group are asked. -->
<script lang="ts">
  import type { Resolver } from '../../api/upstreams'
  import Button from '../../ui/Button.svelte'

  let { resolvers, ids = $bindable() }: { resolvers: Resolver[]; ids: string[] } = $props()

  const label = $props.id()
  let announcement = $state('')

  function nameResolver(id: string) {
    return resolvers.find((resolver) => resolver.id === id)!.name
  }

  // The rows stay and their names change, so the button keeps the focus.
  function moveUp(place: number) {
    announcement = `${nameResolver(ids[place])}, now ${place} of ${ids.length}`
    ids = ids.with(place - 1, ids[place]).with(place, ids[place - 1])
  }
</script>

<div>
  <p class="small" id={label}><strong>Order</strong></p>
  <!-- The role is written out because Safari drops it from a list without bullets. -->
  <!-- svelte-ignore a11y_no_redundant_roles -->
  <ol role="list" class="rows" aria-labelledby={label}>
    {#each ids as id, place (place)}
      <li>
        <span class="caption">{place + 1}</span>
        <span class="name">{nameResolver(id)}</span>
        {#if place > 0}
          <Button icon="up" look="borderless" aria-label="Move {nameResolver(id)} up" onclick={() => moveUp(place)} />
        {/if}
      </li>
    {/each}
  </ol>
  <div class="visually-hidden" role="status">{announcement}</div>
</div>

<style>
  ol {
    margin-top: 6px;
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: calc(var(--control-height) + 9px);
    padding: 4px 0;
  }

  .name {
    flex: 1;
    min-width: 0;
  }
</style>
