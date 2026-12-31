<script lang="ts">
  import Button from '../src/ui/Button.svelte'
  import Checkbox from '../src/ui/Checkbox.svelte'
  import Dialog from '../src/ui/Dialog.svelte'
  import Icon, { type IconName } from '../src/ui/Icon.svelte'
  import Mark from '../src/ui/Mark.svelte'
  import Menu from '../src/ui/Menu.svelte'
  import Status from '../src/ui/Status.svelte'
  import Specimen from './Specimen.svelte'

  const icons: IconName[] = [
    'check', 'chevron', 'close', 'copy', 'down', 'left', 'menu', 'moon', 'more', 'right', 'search', 'sun', 'up',
    'layout-dashboard', 'scroll-text', 'house', 'monitor-smartphone', 'globe', 'shield-ban', 'list-checks', 'network',
    'settings', 'key-round', 'info', 'log-out', 'pause', 'play',
  ]
  let chosen = $state('nothing')
  let isAnswering = $state(false)
  let isAsking = $state(false)

  const nodeActions = $derived([
    {
      text: 'Prefer this node as primary',
      detail: 'no changes for about 10 seconds',
      onChoose: () => (chosen = 'prefer'),
    },
    { text: 'Allow this node to be joined', detail: 'for 10 minutes', onChoose: () => (chosen = 'join') },
    { text: 'Restart', disabled: 'it does not answer', onChoose: () => (chosen = 'restart') },
    { text: 'Open its settings', href: '#settings' },
    { text: 'Remove from the cluster', onChoose: () => (isAsking = true) },
  ])
</script>

<Specimen title="Button">
  <div class="row">
    <Button look="primary">Add name</Button>
    <Button>Update now</Button>
    <Button icon="copy">Copy</Button>
    <Button look="borderless">ada</Button>
    <Button href="#link">A link</Button>
    <Button icon="close" look="borderless" aria-label="Close" />
  </div>
  <div class="row">
    <Button look="primary" disabled={isAnswering ? undefined : 'The cluster is choosing a primary.'}>Save</Button>
    <Button disabled href="#link">A link</Button>
  </div>
  <div class="row">
    <Button kind="danger">Delete group</Button>
    <Button look="primary" kind="danger">Delete group</Button>
    <Button kind="danger" disabled>Delete group</Button>
    <Button look="primary" kind="danger" disabled>Delete group</Button>
  </div>
  <div class="row">
    <Button kind="accent" icon="pause">Pause ad blocking?</Button>
    <Button look="primary" kind="accent" icon="play">Resume ad blocking</Button>
  </div>
  <Checkbox label="The cluster has a primary" bind:checked={isAnswering} />
  <div class="row"><Button look="link">Try again</Button> <Button look="link">Change the address</Button></div>
</Specimen>

<Specimen title="Menu">
  <div class="row">
    <Menu items={nodeActions}>Pause blocking</Menu>
    <Menu items={nodeActions} icon="more" look="borderless" aria-label="Actions for pi-2" />
    <span class="small secondary">Chosen: {chosen}</span>
  </div>
</Specimen>

<Specimen title="Icon, Mark and Status">
  <div class="row">
    {#each icons as name (name)}<Icon {name} />{/each}
  </div>
  <div class="row"><Mark kind="ok" /><Mark kind="warn" /><Mark kind="bad" /><Mark kind="blocked" /></div>
  <div class="lines">
    <Status kind="ok">Updated 3 hours ago</Status>
    <Status kind="warn" detail="Its address cannot be found. The copy from 9 days ago stays in use.">
      <strong>Last updated 9 days ago</strong>
    </Status>
    <Status detail="Its names are not blocked.">Off</Status>
    <p class="small"><Status kind="warn">These numbers cover pi-1 and pi-2 only. nas-1 did not answer.</Status></p>
  </div>
</Specimen>

{#if isAsking}
  <Dialog
    title="Remove pi-2 from the cluster?"
    action={{ text: 'Remove node', kind: 'danger', onChoose: () => (isAsking = false) }}
    onCancel={() => (isAsking = false)}
  />
{/if}
