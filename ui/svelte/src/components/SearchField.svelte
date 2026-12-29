<script lang="ts">
  import Icon from './Icon.svelte'

  let { placeholder }: { placeholder: string } = $props()
</script>

<label>
  <Icon name="search" />
  <input type="search" aria-label="Search" {placeholder} />
</label>

<style>
  label {
    display: flex;
    align-items: center;
    gap: 8px;
    height: var(--control-height);
    padding: 0 10px;
    border: 1px solid var(--ctl);
    border-radius: var(--radius-control);
    color: var(--ink3);
  }

  label:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }

  input {
    flex: 1;
    min-width: 0;
    padding: 1px 2px;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--ink);
    font-size: var(--control-text-size);
  }

  input::placeholder {
    color: var(--ink3);
    opacity: 1;
  }

  @media (width < 768px) {
    label {
      padding: 0 12px;
    }
  }
</style>
