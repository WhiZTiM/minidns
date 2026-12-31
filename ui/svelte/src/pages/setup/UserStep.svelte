<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { createFirstUser, getSetup } from '../../api/setup'
  import { FormState } from '../../formState.svelte'
  import { passwordHint } from '../../password'
  import { closeTo } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Checkbox from '../../ui/Checkbox.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Form from '../../ui/Form.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Section from '../../ui/Section.svelte'
  import Status from '../../ui/Status.svelte'
  import TextField from '../../ui/TextField.svelte'
  import { setupCode } from './setupCode.svelte'
  import SetupCodeField from './SetupCodeField.svelte'
  import SetupFrame from './SetupFrame.svelte'

  const nextHref = '/setup/resolver'

  const setup = load(getSetup)
  const form = new FormState({ name: '', password: '', hasSharedAddresses: false })

  async function save() {
    const isSaved = await form.send((values) =>
      createFirstUser({ ...values, code: setupCode.text.trim(), name: values.name.trim() }),
    )
    if (!isSaved) return
    form.values.password = ''
    setupCode.text = ''
    // Back does not return to a form that cannot be sent twice.
    closeTo(nextHref)
  }
</script>

{#snippet sharedAddresses()}Also answer <code>100.64.0.0/10</code>{/snippet}

<SetupFrame
  title="Make this server yours"
  description="DNS already answers with the usual settings. Only this step is required."
  step={1}
>
  {#if setup.data?.rootUser}
    <p>This is done: {setup.data.rootUser} is the root user of this server.</p>
    <div class="wide-buttons">
      <Button look="primary" href={nextHref}>Go on</Button>
      <Button href="/">Open the dashboard</Button>
    </div>
  {:else if setup.data}
    <Form submitText="Create user and continue" save={form.outcome} onSubmit={save}>
      <SetupCodeField error={form.errors.code} />
      <Section title="The first user">
        <div class="related">
          <p class="small secondary">
            This is the owner, called root, who can change everything. You can add other people later, who may change
            less.
          </p>
          <TextField
            label="User name"
            isName
            autocomplete="username"
            bind:value={form.values.name}
            error={form.errors.name}
          />
          <TextField
            label="Password"
            type="password"
            autocomplete="new-password"
            hint={passwordHint}
            bind:value={form.values.password}
            error={form.errors.password}
          />
          {#if location.protocol === 'http:'}
            <p class="small">
              <Status kind="warn">
                This page is not encrypted. Someone who can watch this network could read the password.
                <a href={setup.data.httpsHref}>Use HTTPS instead</a>. Your browser will warn you there first, because
                it does not know this server yet. That is expected.
              </Status>
            </p>
          {/if}
        </div>
      </Section>
      <Disclosure title="Devices that get answers" summary="All in your home network">
        <div class="lines">
          <p class="small secondary">
            minidns answers devices on the networks this machine is connected to,
            {#each setup.data.networks as network, index (network)}
              {index > 0 ? ' and ' : ''}<code>{network}</code>
            {/each}, and no one else.
          </p>
          <Checkbox
            label={sharedAddresses}
            hint="Some VPNs and internet providers use these addresses. Leave it off if you are not sure."
            bind:checked={form.values.hasSharedAddresses}
          />
        </div>
      </Disclosure>
    </Form>
    <p class="small secondary">
      Do you already have minidns on another machine? <a href="/setup/join">Add this one to it</a>.
    </p>
  {:else if setup.error}
    <EmptyState
      kind="failed"
      title="Setup could not be started."
      action={{ text: 'Retry', onChoose: setup.reload }}
    >
      {setup.error.message}
    </EmptyState>
  {:else}
    <LoadingRows />
  {/if}
</SetupFrame>
