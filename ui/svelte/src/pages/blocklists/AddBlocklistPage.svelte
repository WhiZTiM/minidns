<script lang="ts">
  import { getBlocklists } from '../../api/blocklists'
  import { load } from '../../api/load.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import Page from '../../ui/Page.svelte'
  import Section from '../../ui/Section.svelte'
  import BlocklistAddress from './BlocklistAddress.svelte'

  // The list that gets another address.
  let { id }: { id?: string } = $props()

  const blocklists = load(async () => (id ? getBlocklists() : undefined))
  const list = $derived(blocklists.data?.lists.find((candidate) => candidate.id === id))
  const isNew = $derived(!id || (list && !list.updatedAt))
  const description = $derived.by(() => {
    if (!id) return 'A list of names that minidns should not answer, fetched from a web address.'
    if (isNew && list?.problem) {
      return `The list ${list.name} was saved, but could not be fetched. Nothing is blocked by it yet.`
    }
  })
</script>

<Page
  title={isNew ? 'Add a blocklist' : `Change the address of ${list?.name ?? 'a list'}`}
  {description}
  parents={[{ text: 'Blocklists', href: '/blocklists' }]}
>
  {#if blocklists.error}
    <EmptyState
      kind="failed"
      title="The list could not be loaded."
      action={{ text: 'Retry', onChoose: blocklists.reload }}
    >
      {blocklists.error.message}
    </EmptyState>
  {:else if blocklists.data && !list}
    <EmptyState title="This list is gone." action={{ text: 'Open blocklists', href: '/blocklists' }} />
  {:else if id && !list}
    <LoadingRows />
  {:else}
    <div class="columns">
      <BlocklistAddress {list} />
      <Section title="After you save">
        <div class="lines secondary">
          <p>
            minidns checks the address, downloads the list and adds its names to the blocked names. This takes about a
            minute and does not interrupt DNS.
          </p>
          <p>
            You can leave the page meanwhile. The <a href="/blocklists">Blocklists</a> page shows how far it is, and
            says so if the list could not be fetched.
          </p>
        </div>
      </Section>
    </div>
  {/if}
</Page>
