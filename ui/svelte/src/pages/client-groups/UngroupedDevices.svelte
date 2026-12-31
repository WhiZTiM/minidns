<!-- The devices that are in no group. -->
<script lang="ts">
  import type { ClientGroup, UngroupedDevice } from '../../api/clientGroups'
  import { formatCount } from '../../format'
  import { go } from '../../routing.svelte'
  import Menu from '../../ui/Menu.svelte'
  import Section from '../../ui/Section.svelte'

  interface Props {
    devices: UngroupedDevice[]
    groups: ClientGroup[]
    canChange: boolean
    onAdd: (device: UngroupedDevice, group: ClientGroup) => void
  }
  let { devices, groups, canChange, onAdd }: Props = $props()
</script>

<Section title="In no group">
  <div class="lines">
    <p class="small secondary">Devices that asked today, with their queries. They get what applies to everyone.</p>
    <ul class="rows">
      {#each devices as device (device.address)}
        <li>
          <span>{device.name ?? 'Unnamed device'}</span>
          <a class="quiet" href="/query-log?client={device.address}">
            {formatCount(device.queries)}<span class="visually-hidden">&nbsp;queries</span>
          </a>
          <code class="small secondary">{device.address}</code>
          {#if canChange}
            <Menu
              look="link"
              items={[
                ...groups.map((group) => ({ text: group.name, onChoose: () => onAdd(device, group) })),
                { text: 'New group', onChoose: () => go(`/client-groups/add?address=${device.address}`) },
              ]}
            >
              Add to a group<span class="visually-hidden">: {device.name ?? device.address}</span>
            </Menu>
          {/if}
        </li>
      {/each}
    </ul>
  </div>
</Section>

<style>
  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    justify-items: start;
    gap: 2px 16px;
  }

  a {
    justify-self: end;
    font-variant-numeric: tabular-nums;
  }
</style>
