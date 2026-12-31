<script lang="ts">
  import { deleteBlocklist, updateBlocklist, type Blocklist } from '../../api/blocklists'
  import { formatCount } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import BlocklistFields from './BlocklistFields.svelte'
  import { makeBlocklistForm } from './blocklistForm'
  import BlocklistState from './BlocklistState.svelte'

  interface Props {
    list: Blocklist
    isReadOnly: boolean
    onRefresh: (acceptShrink?: boolean) => void
    onSaved: (isOn: boolean) => void
    onDeleted: () => void
    onClose: () => void
  }
  let { list, isReadOnly, onRefresh, onSaved, onDeleted, onClose }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = makeBlocklistForm(list)
  let isDeleting = $state(false)

  async function save() {
    if (await form.send((settings) => updateBlocklist(list.id, settings))) onSaved(form.values.isOn)
  }

  function finishDeleting() {
    form.finish()
    onDeleted()
  }
</script>

<Drawer kicker="Blocklist" title={list.name} hasChanges={form.hasChanges} {onClose}>
  <div class="lines">
    <BlocklistState {list} onRefresh={isReadOnly ? undefined : onRefresh} />
    <dl class="facts">
      <div>
        <dt>Address</dt>
        <dd>
          <code>{list.address}</code>
          {#if !isReadOnly}<a class="small" href="/blocklists/{list.id}/address">Change</a>{/if}
        </dd>
      </div>
      {#if list.updatedAt}
        <div>
          <dt>Names</dt>
          <dd>{formatCount(list.names)}, of which {formatCount(list.sharedNames)} are on other lists too</dd>
        </div>
        <div>
          <dt>Blocked</dt>
          <dd>
            <a href="/query-log?list={encodeURIComponent(list.name)}">{formatCount(list.blocked)} queries</a>
            in the last 24 hours
          </dd>
        </div>
      {/if}
      {#if list.isUpdatedDaily && list.isOn && list.updatedAt}<div><dt>Next update</dt><dd>In 21 hours</dd></div>{/if}
    </dl>
    {#if !isReadOnly}
      <div class="row">
        <Button disabled={list.fetching !== undefined} onclick={() => onRefresh()}>Update now</Button>
      </div>
    {/if}
  </div>
  <Form
    submitText="Save"
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={{ text: 'Delete list', onChoose: () => (isDeleting = true) }}
  >
    <BlocklistFields
      bind:settings={form.values}
      bind:hasUnchosenText={form.hasUnchosenText}
      errors={form.errors}
      canTurnOff
    />
  </Form>
</Drawer>

{#if isDeleting}
  <DeleteDialog
    title="Delete {list.name}?"
    actionText="Delete list"
    onDelete={() => deleteBlocklist(list.id)}
    onDeleted={finishDeleting}
    onCancel={() => (isDeleting = false)}
  >
    <p>Its {formatCount(list.names)} names are no longer blocked, unless another list has them.</p>
  </DeleteDialog>
{/if}
