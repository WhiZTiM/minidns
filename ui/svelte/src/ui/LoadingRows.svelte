<script lang="ts">
  interface Props {
    count?: number
    // Named after 5 seconds: "Waiting for pi-1 to answer…"
    waitingFor?: string
  }
  let { count = 4, waitingFor }: Props = $props()

  let isSlow = $state(false)

  $effect(() => {
    const timer = setTimeout(() => (isSlow = true), 5000)
    return () => clearTimeout(timer)
  })
</script>

<div aria-busy="true">
  <p class="visually-hidden">Loading</p>
  <div class="placeholders" aria-hidden="true">
    {#each { length: count }}<div class="placeholder"><i></i><i></i><i></i></div>{/each}
  </div>
</div>
<p role="status" class="small secondary">{#if isSlow && waitingFor}Waiting for {waitingFor} to answer…{/if}</p>

<style>
  .placeholders {
    border-top: 1px solid var(--line-strong);
    /* A fast answer comes before them, so that nothing flashes. */
    animation: appear 0s 200ms backwards;
  }

  .placeholder {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    height: 2.25rem;
    border-bottom: 1px solid var(--line);
  }

  i {
    width: 38%;
    height: 10px;
    border-radius: 2px;
    background: var(--hover);
  }

  i + i {
    width: 22%;
  }

  i + i + i {
    width: 16%;
  }

  .placeholder:nth-child(even) i {
    width: 31%;
  }

  .placeholder:nth-child(even) i + i {
    width: 15%;
  }

  .placeholder:nth-child(even) i + i + i {
    width: 9%;
  }

  p:not(:empty) {
    margin-top: 12px;
  }

  @keyframes appear {
    from {
      visibility: hidden;
    }
  }
</style>
