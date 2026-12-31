<script lang="ts" module>
  export type IconName = keyof typeof paths

  const paths = {
    search: 'M7 2.5a4.5 4.5 0 0 1 0 9a4.5 4.5 0 0 1 0-9ZM10.5 10.5 14 14',
    menu: 'M2 4.5h12M2 8h12M2 11.5h12',
    chevron: 'M4 6l4 4 4-4',
    right: 'M6 4l4 4-4 4',
    up: 'M8 13V3M4 7l4-4 4 4',
    down: 'M8 3v10M4 9l4 4 4-4',
    check: 'M3.5 8.5l3 3 6-7',
    more: 'M3.5 7.1a.9.9 0 0 1 0 1.8a.9.9 0 0 1 0-1.8ZM8 7.1a.9.9 0 0 1 0 1.8a.9.9 0 0 1 0-1.8ZM12.5 7.1a.9.9 0 0 1 0 1.8a.9.9 0 0 1 0-1.8Z',
    close: 'M3.5 3.5l9 9M12.5 3.5l-9 9',
    sun: 'M8 5a3 3 0 0 1 0 6a3 3 0 0 1 0-6ZM8 1v2M8 13v2M1 8h2M13 8h2M3 3l1.4 1.4M11.6 11.6 13 13M3 13l1.4-1.4M11.6 4.4 13 3',
    moon: 'M13 9.5A5.5 5.5 0 0 1 6.5 3 5.5 5.5 0 1 0 13 9.5Z',
    copy: 'M7 5.5h5a1.5 1.5 0 0 1 1.5 1.5v5a1.5 1.5 0 0 1-1.5 1.5H7A1.5 1.5 0 0 1 5.5 12V7A1.5 1.5 0 0 1 7 5.5ZM10.5 5.5v-2a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2',
  }
</script>

<script lang="ts">
  let { name, size = 16 }: { name: IconName; size?: number } = $props()
</script>

<svg
  viewBox="0 0 16 16"
  width={size}
  height={size}
  fill="none"
  stroke="currentColor"
  stroke-width="1.5"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <path d={paths[name]} />
</svg>

<style>
  svg {
    flex: none;
  }
</style>
