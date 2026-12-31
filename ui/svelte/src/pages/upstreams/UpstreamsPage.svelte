<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { poll } from '../../api/poll.svelte'
  import { isAtLeast } from '../../api/session'
  import { getUpstreams } from '../../api/upstreams'
  import { getFrame } from '../../frame'
  import { closeTo, go, route } from '../../routing.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import DefaultDrawer from './DefaultDrawer.svelte'
  import GroupDrawer from './GroupDrawer.svelte'
  import ResolverDrawer from './ResolverDrawer.svelte'
  import Resolvers from './Resolvers.svelte'
  import RuleDrawer from './RuleDrawer.svelte'
  import Rules from './Rules.svelte'

  // What the open drawer is about: the id of a resolver, a group or a rule, or "add". Its kind is in the address.
  let { id }: { id?: string } = $props()

  const rulesHref = '/upstreams/rules'
  const addRule = { text: 'Add rule', href: `${rulesHref}/add` }

  const { me } = getFrame()
  const canChange = isAtLeast(me, 'admin')
  const loaded = load(getUpstreams)
  let now = $state(Date.now())

  const upstreams = $derived(loaded.data)
  const groups = $derived(upstreams?.groups ?? [])
  const resolvers = $derived(groups.flatMap((group) => group.resolvers))
  const kind = $derived(route.path.split('/')[2])
  const isRules = $derived(kind === 'rules')
  const tabHref = $derived(isRules ? rulesHref : '/upstreams')
  const actions = $derived.by(() => {
    if (!canChange) return {}
    if (isRules) return upstreams?.rules.length === 0 ? {} : { action: addRule }
    return {
      action: { text: 'Add resolver', href: '/upstreams/resolvers/add' },
      otherActions: [{ text: 'Add group', href: '/upstreams/groups/add' }],
    }
  })

  const resolver = $derived(kind === 'resolvers' ? resolvers.find((resolver) => resolver.id === id) : undefined)
  const group = $derived(kind === 'groups' ? groups.find((group) => group.id === id) : undefined)
  const rule = $derived(isRules ? upstreams?.rules.find((rule) => rule.id === id) : undefined)
  const isDefault = $derived(isRules && id === 'default')
  const isFound = $derived(Boolean(resolver ?? group ?? rule) || isDefault || (id === 'add' && canChange))
  // For something new.
  const chosenGroupId = $derived(
    groups.find((group) => group.id === route.query.get('group'))?.id ?? upstreams?.defaultId ?? '',
  )

  // For the 60 seconds after a change, and to see when a resolver stops answering.
  poll(1, () => (now = Date.now()))
  poll(5, loaded.reload)

  function closeDrawer() {
    closeTo(tabHref)
  }

  async function finishChange() {
    closeDrawer()
    now = Date.now()
    await loaded.reload()
  }

  async function finishGroup(newId?: string) {
    if (!newId) return finishChange()
    await loaded.reload()
    go(`/upstreams/resolvers/add?group=${newId}`)
  }
</script>

<Page
  title="Upstreams"
  description="The resolvers that minidns asks when it does not know a name itself."
  isReadOnly={!canChange}
  {...actions}
  tabs={groups.length > 1 || isRules
    ? [
        { text: 'Resolvers', href: '/upstreams', count: upstreams && resolvers.length },
        { text: 'Routing rules', href: rulesHref, count: upstreams?.rules.length },
      ]
    : undefined}
  currentHref={tabHref}
>
  {#if loaded.error && !upstreams}
    <EmptyState
      kind="failed"
      title="The upstreams could not be loaded."
      action={{ text: 'Retry', onChoose: loaded.reload }}
    >
      {loaded.error.message}
    </EmptyState>
  {:else if isRules}
    <Rules {upstreams} action={canChange ? addRule : undefined} />
  {:else}
    <Resolvers {upstreams} {canChange} {now} />
  {/if}
</Page>

{#if id && upstreams}
  {const common = $derived({ upstreams, isReadOnly: !canChange, onClose: closeDrawer })}
  {#key route.path}
    {#if !isFound}
      <Drawer title="This is gone" onClose={closeDrawer}>
        <EmptyState title="It was deleted, or the address is wrong." />
      </Drawer>
    {:else if kind === 'resolvers'}
      <ResolverDrawer {...common} {resolver} groupId={resolver?.groupId ?? chosenGroupId} onChanged={finishChange} />
    {:else if kind === 'groups'}
      <GroupDrawer {...common} {group} onChanged={finishGroup} />
    {:else if isDefault}
      <DefaultDrawer {...common} onChanged={finishChange} />
    {:else}
      <RuleDrawer {...common} {rule} groupId={rule?.groupId ?? chosenGroupId} onChanged={finishChange} />
    {/if}
  {/key}
{/if}
