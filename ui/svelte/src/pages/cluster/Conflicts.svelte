<!-- Two nodes changed the same items while they were apart. Root chooses which version is kept. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { describeRefusal } from '../../api/api'
  import {
    downloadSides,
    keepSides,
    previewSides,
    type ConflictItem,
    type Merge,
    type Mismatch,
  } from '../../api/conflicts'
  import { load } from '../../api/load.svelte'
  import { formatNames } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Section from '../../ui/Section.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import MergeReport from './MergeReport.svelte'
  import SideTable from './SideTable.svelte'

  interface Props {
    merge: Merge
    isRoot: boolean
    onChanged: () => Promise<void>
  }
  let { merge, isRoot, onChanged }: Props = $props()

  let isSeparate = $state(false)
  let isConfirming = $state(false)
  let error = $state<string>()
  // The place of the side that is kept, by the id of the item.
  let choices = $state(
    untrack(() => {
      const inUse = merge.sides.findIndex((side) => side.isInUse)
      return Object.fromEntries(merge.items.map((item) => [item.id, inUse]))
    }),
  )

  const count = $derived(merge.items.length)
  const items = $derived(count === 1 ? '1 item' : `${count} items`)
  const those = $derived(count === 1 ? 'this item' : `these ${count} items`)
  const nodes = $derived(formatNames(merge.sides.map((side) => side.node)))
  const inUse = $derived(merge.sides.find((side) => side.isInUse)!)
  const kept = $derived(new Set(merge.items.map((item) => choices[item.id])))
  // Undefined if the items are not all kept from the same side.
  const oneSide = $derived(kept.size === 1 ? merge.sides[choices[merge.items[0].id]] : undefined)
  const lost = $derived(merge.sides.filter((side) => side !== oneSide).map((side) => `${side.node}’s`))
  const keepText = $derived.by(() => {
    if (oneSide) return `Keep ${oneSide.node}’s side`
    if (count > 2) return 'Keep the chosen versions'
    return `Keep ${formatNames(merge.items.map(({ id, noun }) => `${merge.sides[choices[id]].node}’s ${noun}`))}`
  })
  const chosen = $derived(JSON.stringify(choices))
  const loadedPreview = load(async () => ({ ...(await previewSides(JSON.parse(chosen))), chosen }))
  // One about another combination would be wrong.
  const preview = $derived(loadedPreview.data?.chosen === chosen ? loadedPreview.data : undefined)
  // One side for everything always works.
  const canKeep = $derived(!isSeparate || (preview !== undefined && !preview.problem))

  const mismatchColumns: Column<Mismatch>[] = [
    { title: 'Problem', text: ({ text }) => text, width: 62, phone: 'title' },
    { title: 'How to clear it', cell: clear, phone: 'second' },
  ]

  function getOptions(hasHint: boolean) {
    return merge.sides.map(({ node, isInUse }, place) => ({
      value: String(place),
      text: `${node}’s side`,
      hint: hasHint ? `The side that ended with ${node}.${isInUse ? ' In use now.' : ''}` : undefined,
    }))
  }

  function describeItem({ title, name }: ConflictItem) {
    return name ? `${title} ${name}` : title
  }

  function chooseForAll(place: string) {
    choices = Object.fromEntries(merge.items.map((item) => [item.id, Number(place)]))
  }

  function switchSeparate() {
    // One side for everything starts with the side of the first item.
    if (isSeparate) chooseForAll(String(choices[merge.items[0].id]))
    isSeparate = !isSeparate
  }

  async function keep() {
    try {
      await keepSides($state.snapshot(choices))
    } catch (refusal) {
      error = describeRefusal(refusal).save.text
      return
    }
    const settled = count === 1 ? 'The conflict is' : count === 2 ? 'Both conflicts are' : `All ${count} conflicts are`
    isConfirming = false
    await onChanged()
    showToast({ text: `${settled} settled.` })
  }

  function cancel() {
    isConfirming = false
    error = undefined
  }
</script>

{#snippet separateLink()}
  {#if isRoot && count > 1}
    <Button look="link" onclick={switchSeparate}>
      {isSeparate ? 'Choose one side for everything' : 'Choose separately'}
    </Button>
  {/if}
{/snippet}
{#snippet clear({ clear: { link, rest } }: Mismatch)}
  <a href={link.href}>{link.text}</a> <span class="secondary">{rest}</span>
{/snippet}

<Verdict kind="warn" title="{nodes} {merge.sides.length > 2 ? 'all' : 'both'} changed the same {items}.">
  They could not reach each other for a while, and each took changes. DNS is answering, with {inUse.node}’s version of
  the {items} for now. Until {isRoot ? 'you choose' : 'root chooses'} a side, {those} cannot be changed. Everything else
  can.
</Verdict>

<Section title="Changed on both sides" aside={separateLink}>
  <div class="related">
    {#if isRoot && !isSeparate}
      <RadioGroup
        label="Which side to keep"
        options={getOptions(true)}
        bind:value={() => String(choices[merge.items[0].id]), chooseForAll}
      />
      <SideTable {merge} {choices} items={merge.items} />
    {:else if isRoot}
      {#each merge.items as item (item.id)}
        <div class="related item">
          <RadioGroup
            label={describeItem(item)}
            options={getOptions(false)}
            bind:value={() => String(choices[item.id]), (place) => (choices[item.id] = Number(place))}
          />
          <SideTable {merge} {choices} items={[item]} isTitleHidden />
        </div>
      {/each}
    {:else}
      <SideTable {merge} items={merge.items} />
    {/if}
    {#if isRoot}
      <div role="status">
        {#if isSeparate && preview?.problem}<Status kind="bad"><strong>{preview.problem}</strong></Status>
        {:else if isSeparate && preview}
          <Status kind="ok">This combination works: nothing in it needs something that only the other side has.</Status>
        {:else if isSeparate && loadedPreview.error}
          <Status kind="bad">This combination could not be checked. {loadedPreview.error.message}</Status>
          <Button look="link" onclick={loadedPreview.reload}>Retry</Button>
        {/if}
      </div>
      <div class="wide-buttons">
        <Button look="primary" disabled={!canKeep} onclick={() => (isConfirming = true)}>
          {keepText}
        </Button>
        <Button onclick={downloadSides}>Export both sides</Button>
      </div>
      <p class="small secondary">Keeping one side discards the other’s version of {those}.</p>
    {/if}
  </div>
</Section>

{#if merge.mismatches.length > 0}
  <Section title="Not settled by choosing a side">
    <Table
      label="Not settled by choosing a side"
      columns={mismatchColumns}
      rows={merge.mismatches}
      getKey={({ id }) => id}
    />
  </Section>
{/if}
<MergeReport {merge} />

{#if isConfirming}
  <Dialog
    title={oneSide ? `Discard ${formatNames(lost)} version of ${items}?` : `Discard the other version of ${items}?`}
    nameToType={oneSide ? merge.sides.find((side) => side !== oneSide)!.node : 'discard'}
    action={{ text: oneSide ? `Discard ${formatNames(lost)} version` : 'Discard the other versions', onChoose: keep }}
    onCancel={cancel}
    {error}
  >
    <p>This cannot be undone.</p>
    <ul class="rows">
      {#each merge.items as item (item.id)}
        <li>{describeItem(item)}: as on {merge.sides[choices[item.id]].node}’s side</li>
      {/each}
    </ul>
  </Dialog>
{/if}

<style>
  .item + .item {
    margin-top: 16px;
  }
</style>
