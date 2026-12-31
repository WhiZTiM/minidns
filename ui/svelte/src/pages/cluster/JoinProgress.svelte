<!-- The steps of adding a node, while they run and after they ended. -->
<script lang="ts">
  import type { Join, JoinFailure } from '../../api/cluster'
  import { formatCount } from '../../format'
  import Button from '../../ui/Button.svelte'
  import CopyText from '../../ui/CopyText.svelte'
  import ProgressSteps from '../../ui/ProgressSteps.svelte'
  import type { Content } from '../../ui/types'
  import Verdict from '../../ui/Verdict.svelte'

  interface Props {
    join: Join
    // Its place among the nodes, in words.
    takesOver: string
    onRetry: () => void
    onChangeAddress: () => void
    onFinish: () => void
  }
  let { join, takesOver, onRetry, onChangeAddress, onFinish }: Props = $props()

  // The reason goes on after the address.
  const failures: Record<JoinFailure, { reason: string; whatToDo: Content }> = {
    unreachable: {
      reason: 'does not answer.',
      whatToDo: 'Check the address, that minidns runs there, and that no firewall closes port 6813.',
    },
    self: { reason: 'is this node.', whatToDo: 'Type the address of the other machine.' },
    auth: {
      reason: 'has another cluster key.',
      whatToDo: 'Copy the key from config.yaml on this node to config.yaml there, and restart minidns there.',
    },
    version: {
      reason: 'runs a version of minidns that does not fit.',
      whatToDo: 'Install the same version of minidns on both machines.',
    },
    not_joinable: { reason: 'is not waiting to be joined.', whatToDo: allowThere },
    wrong_cluster: { reason: 'belongs to another cluster.', whatToDo: 'Remove it from that cluster first.' },
    full: { reason: 'cannot be added.', whatToDo: 'A cluster has eight nodes at most. Remove one first.' },
    busy: { reason: 'is busy.', whatToDo: 'Try again in a minute.' },
  }
  const stepTexts: Content[] = [
    reach,
    'Check that it has the same cluster key',
    'Check that it is waiting to be joined',
    'Copy the settings to it',
    'Start answering DNS there',
  ]

  const failure = $derived(join.failure && failures[join.failure])
  const isDone = $derived(join.step === stepTexts.length)

  function getState(place: number) {
    if (place < join.step) return 'done'
    if (place > join.step) return 'waiting'
    return failure ? 'failed' : 'now'
  }

  function getDetail(place: number) {
    if (place !== join.step) return undefined
    if (failure) return failure.whatToDo
    return join.copied > 0 && place === 3
      ? `${formatCount(join.copied)} of ${formatCount(join.total)} items`
      : undefined
  }
</script>

{#snippet address()}<code>{join.address}</code>{/snippet}
{#snippet reach()}Reach {@render address()}{/snippet}
{#snippet allowThere()}
  <div class="lines">
    <p>
      It is in use, so it must allow this first. On {@render address()}, open Cluster, open the menu of the node and
      choose “Allow this node to be joined”. Or run this there:
    </p>
    <CopyText label="Command" isLabelHidden text="minidns cluster joinable" />
  </div>
{/snippet}
{#snippet title()}
  {#if failure}The node was not added.
  {:else if isDone}{@render address()} answers DNS now.
  {:else}Adding {@render address()} to the cluster.{/if}
{/snippet}

<div class="stack">
  <Verdict kind={failure ? 'bad' : isDone ? 'ok' : undefined} {title}>
    {#if failure}{@render address()} {failure.reason} Nothing was changed on either machine.
    {:else if isDone}
      Set it as another DNS server in your router, so that devices ask it when the first one does not answer.
    {:else}You can leave this page. The node appears under Cluster when it is ready.{/if}
  </Verdict>
  <ProgressSteps steps={stepTexts.map((text, place) => ({ text, state: getState(place), detail: getDetail(place) }))} />
  <dl class="facts">
    <div><dt>Address</dt><dd>{@render address()}</dd></div>
    <div><dt>Takes over</dt><dd>{takesOver}</dd></div>
  </dl>
  {#if failure}
    <div class="wide-buttons end">
      <Button onclick={onChangeAddress}>Change the address</Button>
      <Button look="primary" onclick={onRetry}>Try again</Button>
    </div>
  {:else if isDone}
    <div class="wide-buttons end"><Button look="primary" onclick={onFinish}>Open cluster</Button></div>
  {/if}
</div>

<style>
  .stack {
    max-width: 560px;
  }

  .end {
    justify-content: flex-end;
  }
</style>
