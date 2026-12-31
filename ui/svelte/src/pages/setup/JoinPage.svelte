<!-- Instead of the steps: this machine becomes a node of a cluster that exists. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { getJoin, getSetup, joinCluster } from '../../api/setup'
  import { FormState } from '../../formState.svelte'
  import { formatTime } from '../../format'
  import Button from '../../ui/Button.svelte'
  import CopyText from '../../ui/CopyText.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import ProgressSteps from '../../ui/ProgressSteps.svelte'
  import { setupCode } from './setupCode.svelte'
  import SetupCodeField from './SetupCodeField.svelte'
  import SetupFrame from './SetupFrame.svelte'

  const setup = load(getSetup)
  const join = load(getJoin)
  const form = new FormState({})

  const error = $derived(setup.error ?? join.error)
  const steps = $derived.by(() => {
    if (!join.data) return []
    const { step, until } = join.data
    const isAdded = step === 'copying' || step === 'done'
    const wait = `For 15 minutes, until ${formatTime(until)}. After that, start again from this page.`
    return [
      { text: 'Setup code accepted', state: 'done' as const },
      step === 'expired'
        ? {
            text: 'Your cluster did not add this node',
            state: 'failed' as const,
            detail: 'The 15 minutes are over. Type the setup code again.',
          }
        : {
            text: isAdded ? 'Added by your cluster' : 'Waiting for your cluster to add this node',
            state: isAdded ? ('done' as const) : ('now' as const),
            detail: isAdded ? undefined : wait,
          },
      {
        text: 'Copy the settings and users of the cluster',
        state: step === 'done' ? ('done' as const) : step === 'copying' ? ('now' as const) : ('waiting' as const),
      },
    ]
  })

  poll(2, () => {
    if (join.data?.step === 'waiting' || join.data?.step === 'copying') join.reload()
  })

  function retry() {
    setup.reload()
    join.reload()
  }

  async function start() {
    if (!(await form.send(() => joinCluster(setupCode.text.trim())))) return
    setupCode.text = ''
    await join.reload()
  }
</script>

<SetupFrame
  title="Join an existing cluster"
  description="This machine becomes one more node of your cluster. It needs no user of its own: it takes over the
    cluster’s users and settings."
>
  {#if setup.data && join.data !== undefined}
    {#if join.data}
      {#if join.data.step === 'done'}
        <p>This machine is a node of your cluster now. Log in with a user of the cluster.</p>
      {:else}
        <div class="lines">
          <CopyText label="Address of this node" text={setup.data.address} />
          <p class="small secondary">
            On a node of your cluster, open Cluster, choose “Add node” and type this address.
          </p>
        </div>
      {/if}
      <ProgressSteps {steps} />
      {#if join.data.step === 'done'}<div class="row"><Button look="primary" href="/">Open minidns</Button></div>{/if}
    {/if}
    {#if !join.data || join.data.step === 'expired'}
      <Form submitText="Continue" save={form.outcome} onSubmit={start}>
        <SetupCodeField error={form.errors.code} />
      </Form>
    {/if}
  {:else if error}
    <EmptyState kind="failed" title="This could not be loaded." action={{ text: 'Retry', onChoose: retry }}>
      {error.message}
    </EmptyState>
  {:else}
    <LoadingRows />
  {/if}
  {#if join.data?.step !== 'done'}<p class="small"><a href="/setup">Set up a new server instead</a></p>{/if}
</SetupFrame>
