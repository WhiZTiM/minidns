<!-- A form that fills its column, with a summary of what it saves, as on the board record-answers. -->
<script lang="ts">
  import Disclosure from '../src/ui/Disclosure.svelte'
  import Form from '../src/ui/Form.svelte'
  import Page from '../src/ui/Page.svelte'
  import Section from '../src/ui/Section.svelte'
  import TextField from '../src/ui/TextField.svelte'

  let vpn = $state('192.0.2.200')
  let others = $state('192.0.2.10')
  let client = $state('192.0.2.140')
</script>

{#snippet summary()}
  <strong class="caption">What will be saved</strong>
  <p>
    <code>nas.home.example.com</code> will be <code>{vpn}</code> for VPN, and <code>{others}</code> for everyone else.
  </p>
{/snippet}

<Page
  title="nas.home.example.com"
  isName
  description="minidns reads the answers from the top and uses the first one that fits the client."
  parents={[
    { text: 'Local DNS', href: '#local-dns' },
    { text: 'home.example.com', href: '#zone', isName: true },
  ]}
>
  <div class="columns">
    <Form
      submitText="Save"
      isWide
      onSubmit={() => {}}
      onCancel={() => {}}
      other={{ text: 'Delete name', onChoose: () => {} }}
      {summary}
    >
      <TextField label="VPN" isName bind:value={vpn} />
      <TextField label="Everyone else" isName bind:value={others} />
      <Disclosure title="Advanced" summary="Devices remember an answer for 5 minutes">Nothing here.</Disclosure>
    </Form>
    <Section title="Try it">
      <TextField label="As client" isName bind:value={client} hint="In the group Guests" />
    </Section>
  </div>
</Page>
