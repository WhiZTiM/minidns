<!-- The small square before the label of a colour in the bar and the chart. -->
<script lang="ts">
  let { color }: { color: string } = $props()
</script>

<i style:background={color}></i>

<style>
  i {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 2px;
    /* The colour is what it says. */
    forced-color-adjust: none;
  }
</style>
