<!-- What to do on a node that has no cluster key. -->
<script lang="ts">
  import CopyText from '../../ui/CopyText.svelte'
  import Section from '../../ui/Section.svelte'
  import Verdict from '../../ui/Verdict.svelte'
</script>

<Verdict title="Clustering is off on this node.">
  With a second machine, DNS keeps working when this one stops. Machines find each other with a cluster key, and this
  node has none yet.
</Verdict>
<Section title="To turn it on">
  <div class="steps">
    <CopyText label="1. Make a key on this node" text="minidns cluster keygen" />
    <div class="lines">
      <strong class="small">2. Put the key in config.yaml on this node</strong>
      <pre>cluster:
  key: mdk_…</pre>
    </div>
    <CopyText label="3. Restart minidns" text="systemctl restart minidns" />
    <p class="small secondary">
      After the restart this page offers “Add node”. The key is a secret, and minidns never shows it: every node of the
      cluster gets the same one in its own config.yaml.
    </p>
  </div>
</Section>

<style>
  .steps {
    display: flex;
    flex-direction: column;
    gap: 16px;
    max-width: 560px;
  }

  pre {
    margin: 0;
    padding: 8px 10px;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-control);
    font: 400 var(--type-small) var(--font-names);
    line-height: 1.25rem;
  }
</style>
