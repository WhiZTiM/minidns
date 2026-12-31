<!-- How long an answer is remembered, and the records that are no addresses. -->
<script lang="ts">
  import { tick } from 'svelte'
  import Button from '../../ui/Button.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import { isPhone } from '../../ui/isPhone'
  import Menu from '../../ui/Menu.svelte'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { describeTtl, getTtlOptions } from '../local-dns/ttl'
  import { getOtherErrors, getOthersError, makeOther, type Draft, type OtherType } from './draft'

  interface Props {
    draft: Draft
    zoneTtl: number
    isChecked: boolean
    isOpen: boolean
  }
  let { draft = $bindable(), zoneTtl, isChecked, isOpen = $bindable() }: Props = $props()

  const titles: Record<OtherType, string> = { TXT: 'Text (TXT)', MX: 'Mail server (MX)', SRV: 'Service (SRV)' }

  const id = $props.id()
  let records: HTMLElement

  const count = $derived(draft.others.length)
  const summary = $derived.by(() => {
    const time = `Remembered for ${describeTtl(Number(draft.ttl) || zoneTtl)}`
    if (count === 0) return isPhone.current ? time : `${time}, no other records`
    return `${time}, ${count === 1 ? '1 other record' : `${count} other records`}`
  })
  const othersError = $derived(isChecked ? getOthersError(draft) : undefined)

  async function add(type: OtherType) {
    draft.others.push(makeOther(type))
    await tick()
    records.querySelector<HTMLElement>('[role="group"]:nth-last-child(2) input')?.focus()
  }

  async function remove(index: number) {
    draft.others.splice(index, 1)
    await tick()
    records.querySelector<HTMLElement>(':scope > :last-child button')?.focus()
  }
</script>

<Disclosure title="Advanced" {summary} bind:isOpen>
  <div class="related">
    <Select
      label="Devices remember the answer for"
      bind:value={draft.ttl}
      options={[{ value: '', text: describeTtl(zoneTtl), detail: 'As the zone' }, ...getTtlOptions(Number(draft.ttl))]}
      hint={draft.answers.length > 1
        ? 'Devices may keep an old answer for this long after changing network.'
        : undefined}
    />
    <div class="related" bind:this={records}>
      <strong class="small">Other records for this name</strong>
      {#each draft.others as other, index (other.id)}
        {const errors = $derived(isChecked ? getOtherErrors(other) : undefined)}
        <div role="group" aria-labelledby="{id}-{other.id}">
          <div class="title">
            <strong class="small caption" id="{id}-{other.id}">{titles[other.type]}</strong>
            <span class="small">
              <Button look="link" aria-label="Remove {titles[other.type]}" onclick={() => remove(index)}>Remove</Button>
            </span>
          </div>
          {#if other.type === 'TXT'}
            <TextField label="Text" isName bind:value={other.value} error={errors?.value} />
          {:else}
            <div class="fields">
              <div class="server">
                <TextField
                  label={other.type === 'MX' ? 'Mail server' : 'Server'}
                  isName
                  bind:value={other.value}
                  error={errors?.value}
                />
              </div>
              {#if other.type === 'SRV'}
                <div class="number">
                  <TextField label="Port" inputmode="numeric" bind:value={other.port} error={errors?.port} />
                </div>
              {/if}
              <div class="number">
                <TextField label="Priority" inputmode="numeric" bind:value={other.priority} error={errors?.priority} />
              </div>
              {#if other.type === 'SRV'}
                <div class="number">
                  <TextField label="Weight" inputmode="numeric" bind:value={other.weight} error={errors?.weight} />
                </div>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
      {#if othersError}<p class="small"><Status kind="bad"><strong>{othersError}</strong></Status></p>{/if}
      <div>
        <Menu
          items={(['TXT', 'MX', 'SRV'] as const).map((type) => ({ text: titles[type], onChoose: () => add(type) }))}
        >
          {count === 0 ? 'Add a record' : 'Add another record'}
        </Menu>
      </div>
    </div>
  </div>
</Disclosure>

<style>
  .title {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 8px;
  }

  .fields {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
  }

  .server {
    flex: 1 1 200px;
    min-width: 0;
  }

  .number {
    flex: 0 0 76px;
  }

  /* An input has a width of its own otherwise. */
  .number :global(input) {
    min-width: 0;
  }
</style>
