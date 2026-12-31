<!-- Shows and changes a name that was allowed or blocked by hand, or adds one. -->
<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { addFilter, removeFilter, updateFilter, type Filter } from '../../api/filters'
  import { load } from '../../api/load.svelte'
  import { formatAge, formatCount } from '../../format'
  import { FormState } from '../../formState.svelte'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import Select from '../../ui/Select.svelte'
  import TextField from '../../ui/TextField.svelte'

  interface Props {
    action: Filter['action']
    // Left out to add one.
    filter?: Filter
    isReadOnly: boolean
    onSaved: (filter: Filter) => void
    onRemoved?: () => void
    onClose: () => void
  }
  let { action, filter, isReadOnly, onSaved, onRemoved, onClose }: Props = $props()

  const everyone = 'everyone'

  const known = load(getKnownClients)
  // A blocked name is usually a whole site, and an allowed name one exception.
  // svelte-ignore state_referenced_locally
  const form = new FormState({
    name: filter?.name ?? '',
    covers: (filter?.coversSubdomains ?? action === 'block') ? 'below' : 'only',
    clients: filter?.group ? `group ${filter.group.id}` : everyone,
  })

  const name = $derived(form.values.name.trim())
  const verb = $derived(action === 'allow' ? 'Allow' : 'Block')
  // The group of the name is there before the others are loaded.
  const groups = $derived(known.data?.groups ?? (filter?.group ? [filter.group] : []))

  async function save() {
    if (filter && !form.hasChanges) return onClose()
    let saved: Filter | undefined
    await form.send(async ({ covers, clients }) => {
      const choice = {
        coversSubdomains: covers === 'below',
        groupId: clients === everyone ? undefined : clients.slice('group '.length),
      }
      saved = filter ? await updateFilter(filter.id, choice) : await addFilter({ ...choice, name, action })
    })
    if (saved) onSaved(saved)
  }

  async function remove() {
    if (await form.send(() => removeFilter(filter!.id))) onRemoved?.()
  }
</script>

{#snippet only()}Only {#if name}<code>{name}</code>{:else}this name{/if}{/snippet}
{#snippet below()}{#if name}<code>{name}</code>{:else}This name{/if} and every name below it{/snippet}

<Drawer
  kicker={filter && (action === 'allow' ? 'Allowed name' : 'Blocked name')}
  title={filter?.name ?? (action === 'allow' ? 'Add an allowed name' : 'Add a blocked name')}
  isName={filter !== undefined}
  hasChanges={form.hasChanges}
  {onClose}
>
  {#if filter}
    <div class="lines">
      <dl class="facts">
        <div><dt>Added</dt><dd>{formatAge(filter.addedAt)} by {filter.addedBy}</dd></div>
        <div>
          <dt>Asked for</dt>
          <dd>
            {#if filter.queries > 0}
              <a href="/query-log?name={encodeURIComponent(filter.name)}">{formatCount(filter.queries)} times</a>
              in the last 24 hours
            {:else}Not in the last 24 hours{/if}
          </dd>
        </div>
      </dl>
      <div class="row">
        <Button href="/lookup?name={encodeURIComponent(filter.name)}">Check what happens now</Button>
      </div>
    </div>
  {/if}
  <Form
    submitText={filter ? 'Save' : `${verb} name`}
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={filter && { text: 'Remove name', onChoose: remove }}
  >
    {#if !filter}
      <TextField
        label="Name"
        isName
        autocomplete="off"
        bind:value={form.values.name}
        hint="As a device asks for it, without https:// and without a path."
        error={form.errors.name}
      />
    {/if}
    <RadioGroup
      label="Covers"
      bind:value={form.values.covers}
      options={[
        { value: 'only', text: only },
        { value: 'below', text: below },
      ]}
    />
    <Select
      label="For"
      bind:value={form.values.clients}
      options={[
        { value: everyone, text: 'Everyone' },
        ...groups.map((group) => ({ value: `group ${group.id}`, text: group.name })),
      ]}
      error={form.errors.groupId}
    />
    {#if !isReadOnly}
      <p class="small secondary">
        {#if action === 'block'}Who asks for it is told that it does not exist.{/if}
        A device may remember the old answer for up to a minute.
      </p>
    {/if}
    {#if !filter}
      <p class="small secondary">
        {#if action === 'allow'}
          Not sure which name is blocked? The <a href="/query-log?result=blocked">query log</a> shows what a device
          asked for, and <a href="/lookup">Lookup</a> shows what it would get now.
        {:else}
          To block many names at once, <a href="/blocklists/add">add a blocklist</a>.
        {/if}
      </p>
    {/if}
  </Form>
</Drawer>
