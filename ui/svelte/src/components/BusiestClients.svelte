<script lang="ts">
  import { formatCount } from '../format'
  import { isPhone } from '../layout'
  import type { Dashboard } from '../mockRedesign'
  import PageLink from './PageLink.svelte'

  let { clients }: { clients: Dashboard['topClients'] } = $props()
</script>

<section>
  <div class="title-row">
    <h2>Busiest clients</h2>
    <PageLink class="link">All clients</PageLink>
  </div>
  {#if isPhone.current}
    <ul class="rows">
      {#each clients as client (client.address)}
        <li>
          <div class="row-line">
            <PageLink class="quiet-link">{client.name}</PageLink>
            <PageLink class="quiet-link number">{formatCount(client.queries)}</PageLink>
          </div>
          <div class="address secondary">{client.address}</div>
        </li>
      {/each}
    </ul>
  {:else}
    <table class="table" aria-label="Busiest clients">
      <thead>
        <tr>
          <th scope="col" class="client-column">Client</th>
          <th scope="col" class="address-column">Address</th>
          <th scope="col" class="number">Queries</th>
        </tr>
      </thead>
      <tbody>
        {#each clients as client (client.address)}
          <tr>
            <th scope="row"><PageLink class="quiet-link">{client.name}</PageLink></th>
            <td><span class="name secondary">{client.address}</span></td>
            <td class="number"><PageLink class="quiet-link number">{formatCount(client.queries)}</PageLink></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</section>

<style>
  .client-column {
    width: 46%;
  }

  .address-column {
    width: 34%;
  }

  li {
    padding: 8px 0;
  }

  .address {
    font-family: var(--font-names);
    font-size: var(--small-size);
    line-height: var(--small-line);
    overflow-wrap: anywhere;
  }
</style>
