<script lang="ts">
  import { addBlocklist } from '../../api/blocklists'
  import { FormState } from '../../formState.svelte'
  import { closeTo } from '../../routing.svelte'
  import Form from '../../ui/Form.svelte'
  import RadioGroup from '../../ui/RadioGroup.svelte'
  import TextField from '../../ui/TextField.svelte'
  import SetupFrame from './SetupFrame.svelte'

  const lists = {
    small: { name: 'Small list', address: 'https://lists.example.com/small.txt' },
    large: { name: 'Large list', address: 'https://lists.example.com/large.txt' },
  }

  const form = new FormState({ choice: 'small' as 'small' | 'large' | 'own', address: '' })

  async function save() {
    const isSaved = await form.send(({ choice, address }) =>
      addBlocklist({
        ...(choice === 'own' ? { name: 'My list', address: address.trim() } : lists[choice]),
        kind: 'block',
        appliesTo: 'everyone',
        clients: [],
        isUpdatedDaily: true,
        isOn: true,
      }),
    )
    if (isSaved) finish()
  }

  function finish() {
    closeTo('/')
  }
</script>

<SetupFrame
  title="Block ads and trackers?"
  description="A blocklist has the addresses of ads and trackers. minidns does not answer for them, so they do not load on
    any device. You can change lists at any time."
  step={3}
>
  <Form
    submitText="Finish setup"
    save={form.outcome}
    cancelText="Skip"
    other={{ text: 'Back', onChoose: () => closeTo('/setup/resolver') }}
    onSubmit={save}
    onCancel={finish}
  >
    <RadioGroup
      label="Blocklist"
      isLabelHidden
      options={[
        { value: 'small', text: 'A small list', hint: 'A good start, with about 90,000 addresses. Sites rarely stop working.' },
        { value: 'large', text: 'A large list', hint: 'About 600,000 addresses. Now and then a site stops working.' },
        { value: 'own', text: 'My own list', hint: 'From a web address.' },
      ]}
      bind:value={form.values.choice}
    />
    {#if form.values.choice === 'own'}
      <TextField
        label="Address of the list"
        type="url"
        isName
        placeholder="https://lists.example.org/ads.txt"
        bind:value={form.values.address}
        error={form.errors.address}
      />
    {/if}
    <p class="small secondary">
      “Skip” blocks nothing. If a site stops working later, look in the query log, the list of everything that your
      devices asked for. It shows what was blocked and lets you allow it.
    </p>
  </Form>
</SetupFrame>
