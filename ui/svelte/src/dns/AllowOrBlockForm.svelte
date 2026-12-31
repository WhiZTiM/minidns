<script lang="ts">
  import Button from '../ui/Button.svelte'
  import RadioGroup from '../ui/RadioGroup.svelte'
  import SaveState from '../ui/SaveState.svelte'
  import Select from '../ui/Select.svelte'
  import type { Save } from '../ui/types'

  type Decision = 'allow' | 'block'

  interface Props {
    decision: Decision
    name: string
    groups: { id: string; name: string }[]
    save?: Save
    disabled?: boolean | string
    // Without a group it is for everyone.
    onDecide: (choice: { name: string; action: Decision; coversSubdomains: boolean; groupId?: string }) => void
  }
  let { decision, name, groups, save, disabled, onDecide }: Props = $props()

  const everyone = 'everyone'
  const verb = $derived(decision === 'allow' ? 'Allow' : 'Block')

  // A blocked name is usually a whole site, and an allowed name one exception.
  // svelte-ignore state_referenced_locally
  let covers = $state<'only' | 'below' | ''>(decision === 'allow' ? 'only' : 'below')
  let clients = $state(everyone)

  const isWaiting = $derived(save?.kind === 'saving' || disabled)

  function decide(event: SubmitEvent) {
    event.preventDefault()
    if (isWaiting) return
    const groupId = clients === everyone ? undefined : clients.slice('group '.length)
    onDecide({ name, action: decision, coversSubdomains: covers === 'below', groupId })
  }
</script>

{#snippet only()}Only <code>{name}</code>{/snippet}
{#snippet below()}<code>{name}</code> and every name below it{/snippet}

<form class="related" novalidate onsubmit={decide}>
  <RadioGroup
    label={verb}
    isLabelHidden
    bind:value={covers}
    options={[
      { value: 'only', text: only },
      { value: 'below', text: below },
    ]}
  />
  <div class="field-row">
    <Select
      label="For"
      bind:value={clients}
      options={[
        { value: everyone, text: 'Everyone' },
        ...groups.map((group) => ({ value: `group ${group.id}`, text: group.name })),
      ]}
    />
    <Button type="submit" look="primary" disabled={Boolean(isWaiting)}>{verb} name</Button>
  </div>
  <div>
    <SaveState {save} />
    <p class="small caption">
      {#if typeof disabled === 'string'}{disabled}
      {:else if decision === 'allow'}A device may remember the old answer for up to a minute.
      {:else}
        Who asks for it is told that it does not exist. A device may remember the old answer for up to a minute.
      {/if}
    </p>
  </div>
</form>

<style>
  form {
    max-width: 560px;
  }

  p {
    text-wrap: pretty;
  }
</style>
