<!-- A small piece of a colour, before the word that says what it means in a chart. -->
<script lang="ts">
  interface Props {
    color: string
    // For a colour that is hard to see on the page.
    borderColor?: string
    // A short line, for a chart of lines.
    isLine?: boolean
  }
  let { color, borderColor, isLine }: Props = $props()
</script>

<i class={{ line: isLine }} style:background={color} style:outline={borderColor && `1px solid ${borderColor}`}></i>

<style>
  i {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 2px;
    /* The colour is what it says. */
    forced-color-adjust: none;
  }

  .line {
    width: 14px;
    height: 3px;
  }
</style>
