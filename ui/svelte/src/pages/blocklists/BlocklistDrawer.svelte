<!-- Shows and changes a list, or adds one. -->
<script lang="ts">
  import { addBlocklist, deleteBlocklist, updateBlocklist, type Blocklist } from '../../api/blocklists'
  import { formatCount } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import Form from '../../ui/Form.svelte'
  import DeleteDialog from '../DeleteDialog.svelte'
  import BlocklistFields from './BlocklistFields.svelte'
  import { makeBlocklistForm } from './blocklistForm'
  import BlocklistProblem from './BlocklistProblem.svelte'
  import BlocklistState from './BlocklistState.svelte'
  import { hasProblem } from './describe'

  interface Props {
    // Left out to add one.
    list?: Blocklist
    isReadOnly: boolean
    onRefresh?: (acceptShrink?: boolean) => void
    onSaved: (isOn: boolean) => void
    onDeleted?: () => void
    onClose: () => void
  }
  let { list, isReadOnly, onRefresh, onSaved, onDeleted, onClose }: Props = $props()

  // svelte-ignore state_referenced_locally
  const form = makeBlocklistForm(list)
  let isDeleting = $state(false)

  async function save() {
    if (list && !form.hasChanges) return onClose()
    const isSaved = await form.send((settings) => {
      return list ? updateBlocklist(list.id, settings) : addBlocklist(settings)
    })
    if (isSaved) onSaved(form.values.isOn)
  }

  function finishDeleting() {
    form.finish()
    onDeleted?.()
  }
</script>

<Drawer
  kicker={list && 'Blocklist'}
  title={list?.name ?? 'Add a blocklist'}
  hasChanges={form.hasChanges}
  {onClose}
>
  {#if list}
    <div class="lines">
      <BlocklistState {list} />
      {#if hasProblem(list)}<BlocklistProblem {list} onRefresh={isReadOnly ? undefined : onRefresh} />{/if}
      {#if list.updatedAt}
        <dl class="facts">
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
          {#if list.isUpdatedDaily && list.isOn}<div><dt>Next update</dt><dd>In 21 hours</dd></div>{/if}
        </dl>
      {/if}
      {#if !isReadOnly}
        <div class="row">
          <Button disabled={list.fetching !== undefined} onclick={() => onRefresh?.()}>Update now</Button>
        </div>
      {/if}
    </div>
  {/if}
  <Form
    submitText={list ? 'Save' : 'Add list'}
    save={form.save}
    {isReadOnly}
    onSubmit={save}
    onCancel={onClose}
    other={list && { text: 'Delete list', kind: 'danger', onChoose: () => (isDeleting = true) }}
  >
    <BlocklistFields {form} {list} {isReadOnly} />
    {#if !list}
      <p class="small secondary">
        After you save, minidns downloads the list, which takes about a minute and does not interrupt DNS.
      </p>
    {/if}
  </Form>
</Drawer>

{#if list && isDeleting}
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
