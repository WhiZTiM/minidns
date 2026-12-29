<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { HTMLAnchorAttributes } from 'svelte/elements'

  // A link to a page that does not exist yet. It looks and takes focus like a link, but goes nowhere.
  let { children, ...attributes }: { children: Snippet } & HTMLAnchorAttributes = $props()
</script>

<a {...attributes} href="#top" onclick={(event) => event.preventDefault()}>{@render children()}</a>
