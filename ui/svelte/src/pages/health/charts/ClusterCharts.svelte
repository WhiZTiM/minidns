<script lang="ts">
  import ClusterDetails from './ClusterDetails.svelte'
  import { listClusterValues } from './listValues'
  import Measured from './Measured.svelte'
</script>

<Measured label="Measurements of the cluster" listValues={listClusterValues}>
  {#snippet charts(measurements)}<ClusterDetails {measurements} />{/snippet}
</Measured>
