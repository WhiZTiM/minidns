<!-- The end of setup: the first queries have arrived. It also says so if a router stands between. -->
<script lang="ts">
  import type { FirstQueries, Query } from '../../api/querylog'
  import { describeResult } from '../../dns/queries'
  import { formatCount, formatTimeWithSeconds } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import Verdict from '../../ui/Verdict.svelte'
  import RouterHelp from './RouterHelp.svelte'

  interface Props {
    first: FirstQueries
    // Of this server.
    address: string
    onOpen: () => void
  }
  let { first, address, onOpen }: Props = $props()

  const columns: Column<Query>[] = [
    { title: 'Time', text: (query) => formatTimeWithSeconds(query.time), width: 12, phone: 'title-end' },
    { title: 'From', kind: 'name', text: (query) => query.client.address, width: 20, phone: 'second-end' },
    { title: 'Name', kind: 'name', text: (query) => query.name, width: 34, phone: 'title' },
    { title: 'Result', cell: result, width: 22, phone: 'second' },
    { title: 'Took', kind: 'number', text: ({ tookMs }) => (tookMs ? `${tookMs} ms` : ''), phone: 'more' },
  ]
</script>

{#snippet result(query: Query)}
  {const { kind, text } = $derived(describeResult(query))}
  {#if kind}<Status {kind}>{text}</Status>{:else}{text}{/if}
{/snippet}

{#snippet actions()}
  <div class="wide-buttons">
    <Button look="primary" onclick={onOpen}>Open the dashboard</Button>
    <Button href="/query-log">Open the query log</Button>
  </div>
{/snippet}

<div class="stack">
  {#if first.onlySource}
    <Verdict kind="warn" title="DNS is working, but every query comes from your router." isPageTitle {actions}>
      All {formatCount(first.count)} queries so far came from <code>{first.onlySource}</code>. Your router asks on
      behalf of its devices, so minidns cannot tell them apart.
    </Verdict>
    <div>
      <dl class="facts">
        <div><dt>Still works</dt><dd>Names are answered and blocked, the same for every device.</dd></div>
        <div>
          <dt>Does not work</dt>
          <dd>Rules for one device or group, and numbers for each device. Everything is counted as the router.</dd>
        </div>
        <div>
          <dt>To change it</dt>
          <dd>
            In the router’s settings for the local network, give out <code>{address}</code> as the DNS server. Devices
            then ask minidns themselves.
          </dd>
        </div>
      </dl>
      <RouterHelp {address} />
    </div>
  {:else}
    <Verdict kind="ok" title="DNS is working. The first query has arrived." isPageTitle {actions}>
      First query received from <code>{first.queries[0].client.address}</code> at
      {formatTimeWithSeconds(first.queries[0].time)}. Your devices now ask minidns for names.
    </Verdict>
  {/if}
</div>

<Section title={first.onlySource ? 'The latest queries' : 'The first queries'}>
  <Table label="Queries" {columns} rows={first.queries} getKey={(query) => query.id} />
</Section>

<style>
  .stack {
    max-width: 720px;
  }
</style>
