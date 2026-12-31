<!-- How far the first download of a list is. -->
<script lang="ts">
  import { describeRefusal } from '../../api/api'
  import { deleteBlocklist, type Blocklist } from '../../api/blocklists'
  import { formatCount } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import ProgressSteps from '../../ui/ProgressSteps.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import { describeClients } from './describe'

  interface Props {
    list: Blocklist
    onDeleted: () => void
    onClose: () => void
  }
  let { list, onDeleted, onClose }: Props = $props()

  const steps = $derived.by(() => {
    const { step, megabytes, lines } = list.fetching!
    const size = `${megabytes} MB, ${formatCount(lines)} lines`
    return [
      { text: 'Check the address', state: getState(1, step) },
      { text: 'Download the list', state: getState(2, step), detail: step === 2 ? `${size} so far` : undefined },
      {
        text: 'Add its names to the blocked names',
        state: getState(3, step),
        detail: 'This does not interrupt DNS.',
      },
    ]
  })

  function getState(number: number, current: number): 'done' | 'now' | 'waiting' {
    if (number < current) return 'done'
    return number === current ? 'now' : 'waiting'
  }

  async function stop() {
    try {
      await deleteBlocklist(list.id)
      onDeleted()
    } catch (error) {
      showToast({ text: describeRefusal(error).save.text! })
    }
  }
</script>

<Drawer kicker="New blocklist" title={list.name} {onClose}>
  <p class="secondary">
    minidns is fetching this list. It takes about a minute. You can close this and go on; the list starts blocking when
    the last step is done.
  </p>
  <ProgressSteps {steps} />
  <dl class="facts">
    <div><dt>Address</dt><dd><code>{list.address}</code></dd></div>
    <div><dt>Applies to</dt><dd>{describeClients(list)}</dd></div>
    <div><dt>Updates</dt><dd>{list.isUpdatedDaily ? 'Every day' : 'Only when you choose “Update now”'}</dd></div>
  </dl>
  <div class="end">
    <Button onclick={stop}>Stop and delete list</Button>
    <Button onclick={onClose}>Close</Button>
  </div>
</Drawer>

<style>
  .end {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 8px;
    margin-top: auto;
  }
</style>
