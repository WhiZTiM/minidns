<!-- The method of an operation, in the colour that most API pages give it. -->
<script lang="ts">
  let { method }: { method: string } = $props()
</script>

<strong class={method.toLowerCase()}>{method}</strong>

<style>
  /* All as wide as DELETE, so that the paths stand below each other. */
  strong {
    display: inline-block;
    min-width: calc(6ch + 12px);
    padding: 0 6px;
    border-radius: var(--radius-small);
    background: var(--panel);
    font: 600 var(--type-caption) var(--font-names);
    text-align: center;
  }

  .get {
    background: var(--accent-tint);
    color: var(--accent-text);
  }

  .post {
    background: var(--ok-tint);
    color: var(--ok-text);
  }

  .put,
  .patch {
    background: var(--warn-tint);
    color: var(--warn-text);
  }

  .delete {
    background: var(--danger-tint);
    color: var(--danger-text);
  }
</style>
