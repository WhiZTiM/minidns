<!--
  One name with all its addresses. It starts as two fields. Only for a name that answers some clients differently is
  there a list of answers, and beside it what each client gets.
-->
<script lang="ts">
  import { tick } from 'svelte'
  import { ApiError, describeRefusal } from '../../api/api'
  import { isInConflict } from '../../api/cluster'
  import { load } from '../../api/load.svelte'
  import {
    addZone,
    checkDraft,
    deleteName,
    findZoneOf,
    getName,
    saveName,
    type LocalName,
    type Unlisted,
    type Zone,
  } from '../../api/zones'
  import { readPrefix } from '../../dns/addresses'
  import type { KnownClients } from '../../dns/clients'
  import { getFrame } from '../../frame'
  import { formatNames } from '../../format'
  import { askBeforeLeaving, closeTo } from '../../routing.svelte'
  import Button from '../../ui/Button.svelte'
  import Dialog from '../../ui/Dialog.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import { focusPageTitle } from '../../ui/focus'
  import Form from '../../ui/Form.svelte'
  import { isPhone } from '../../ui/isPhone'
  import Page from '../../ui/Page.svelte'
  import Section from '../../ui/Section.svelte'
  import { showToast, toasts } from '../../ui/showToast.svelte'
  import TextField from '../../ui/TextField.svelte'
  import type { Save } from '../../ui/types'
  import { getDomainError, getFullNameError, isFullName, readName } from '../local-dns/names'
  import ZoneFields from '../local-dns/ZoneFields.svelte'
  import Advanced from './Advanced.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import AnswerList from './AnswerList.svelte'
  import { readCheck } from './check'
  import Conflict from './Conflict.svelte'
  import {
    getPointsTo,
    getValueError,
    hasAnswerError,
    hasDifferentOthers,
    hasOthersError,
    makeBody,
    makeDraft,
    readDraft,
    setPointsTo,
    type Draft,
  } from './draft'
  import Summary from './Summary.svelte'
  import TryIt from './TryIt.svelte'

  interface Props {
    // Left out for a new name.
    saved?: LocalName
    // The zone whose page led here.
    fromZone?: string
    zones: Zone[]
    known: KnownClients
  }
  let { saved, fromZone, zones, known }: Props = $props()

  const frame = getFrame()
  const newZoneTtl = 300

  // The page makes a new editor for another name, so what was saved is only read once.
  // svelte-ignore state_referenced_locally
  let base = $state.raw(saved)
  // svelte-ignore state_referenced_locally
  let draft = $state(saved ? readDraft(saved, known) : makeDraft())
  // svelte-ignore state_referenced_locally
  let isList = $state(needsList(draft))
  // svelte-ignore state_referenced_locally
  let unchanged = $state.raw(JSON.stringify(makeBody(draft)))
  let typedName = $state('')
  let typedZone = $state<string>()
  let unlisted = $state<Unlisted | ''>('')
  let madeZones = $state.raw<Zone[]>([])
  let client = $state('')
  // svelte-ignore state_referenced_locally
  let settled = $state.raw({ draft: $state.snapshot(draft), name: '', client: '' })
  let openIds = $state<number[]>([])
  let isAdvancedOpen = $state(false)
  let isChecked = $state(false)
  let isDeleting = $state(false)
  let deleteError = $state<string>()
  let save = $state.raw<Save>()
  let takenName = $state<string>()
  let theirs = $state.raw<LocalName>()
  let list = $state<AnswerList>()

  const name = $derived(base?.name ?? readName(typedName))
  const isLocked = $derived(base !== undefined && isInConflict(frame.cluster, 'name', base.name))
  const allZones = $derived([...zones, ...madeZones])
  const zone = $derived(findZoneOf(name, allZones))
  const zoneName = $derived((zone ?? allZones.find((other) => other.name === fromZone))?.name)
  const zoneHref = $derived(zoneName ? `/local-dns/${encodeURIComponent(zoneName)}` : '/local-dns')
  const zoneTtl = $derived(zone?.ttl ?? newZoneTtl)
  const isZoneMissing = $derived(isFullName(settled.name) && !findZoneOf(settled.name, allZones))
  const newZone = $derived(isZoneMissing ? readName(typedZone ?? proposeZone(settled.name)) : undefined)
  const last = $derived(draft.answers[draft.answers.length - 1])
  const hasChanges = $derived.by(() => {
    if (save?.kind === 'saved') return false
    const hasUnchosenClient = draft.answers.some((answer) => answer.hasUnchosenClient)
    return typedName !== '' || hasUnchosenClient || JSON.stringify(makeBody(draft)) !== unchanged
  })

  const nameError = $derived.by(() => {
    if (base) return undefined
    if (name === takenName) return 'This name exists already.'
    return getFullNameError(name.replace(/^\*\./, ''))
  })
  const newZoneError = $derived.by(() => {
    if (newZone === undefined) return undefined
    const isAbove = findZoneOf(name, [{ name: newZone }])
    return getDomainError(newZone) ?? (isAbove ? undefined : `${name} does not end with this name.`)
  })
  const wrongField = $derived.by(() => {
    if (nameError) return { title: 'Name', isEmpty: !name }
    if (newZoneError) return { title: 'Zone', isEmpty: !newZone }
    const wrong = draft.answers.findIndex((answer) => getValueError(answer, draft.others))
    if (wrong < 0) return hasOthersError(draft) ? { title: 'Advanced', isEmpty: false } : undefined
    const isEmpty = !getPointsTo(draft.answers[wrong]).trim()
    if (!isList) return { title: 'Points to', isEmpty }
    if (wrong < draft.answers.length - 1) return { title: `Answer ${wrong + 1}`, isEmpty }
    return { title: wrong === 0 ? 'Everyone' : 'Everyone else', isEmpty }
  })

  const clientError = $derived(
    settled.client && readPrefix(settled.client)?.addressCount !== 1n
      ? 'Give one address, such as 192.0.2.140.'
      : undefined,
  )
  const loadedCheck = load(async () => {
    const { answers, others } = settled.draft
    // An answer that is still empty can be checked, but not one with a typing mistake.
    const isWrong = answers.some((answer) => getPointsTo(answer).trim() && getValueError(answer, others))
    if (answers.length === 1 || isWrong) return undefined
    const address = clientError ? undefined : readPrefix(settled.client)?.text
    return readCheck(await checkDraft(makeBody(settled.draft), address), answers)
  })
  const check = $derived(loadedCheck.data)
  const tried = $derived.by(() => {
    if (draft.answers.length === 1) return 'Everyone gets this answer'
    if (!check) return 'What a client gets'
    const { address, groups, id } = check.client
    const place = draft.answers.findIndex((answer) => answer.id === id)
    const gets = place === draft.answers.length - 1 ? 'the last answer' : `answer ${place + 1}`
    return `${address}, in ${groups.length > 0 ? formatNames(groups) : 'no group'}, gets ${gets}`
  })

  askBeforeLeaving(() => hasChanges && (name || 'the new name'))

  $effect(() => {
    const typed = { draft: $state.snapshot(draft), name, client: client.trim() }
    const timer = setTimeout(() => (settled = typed), 300)
    return () => clearTimeout(timer)
  })

  // The two fields can only show addresses or an alias for everyone.
  function needsList({ answers }: Draft) {
    return answers.length > 1 || !['addresses', 'alias'].includes(answers[0].kind)
  }

  function proposeZone(fullName: string) {
    const labels = fullName.replace(/^\*\./, '').split('.')
    return (labels.length > 2 ? labels.slice(1) : labels).join('.')
  }

  async function answerDifferently() {
    isList = true
    await tick()
    list?.add()
  }

  async function submit() {
    isChecked = true
    // The last change may not have settled yet.
    settled = { draft: $state.snapshot(draft), name, client: client.trim() }
    if (openWhatIsWrong()) {
      save = undefined
      await tick()
      save = { kind: 'refused' }
      return
    }

    save = { kind: 'saving' }
    try {
      if (newZone && unlisted) {
        const made = { name: newZone, unlisted, ttl: newZoneTtl }
        await addZone(made)
        madeZones = [made]
      }
      await saveName(name, makeBody($state.snapshot(draft)), base?.version)
      finish(`Saved ${name}.`)
    } catch (error) {
      if (await showConflict(error)) return
      const refusal = describeRefusal(error)
      if (refusal.fields.name) takenName = name
      save = refusal.save
    }
  }

  // Returns whether something has to be corrected.
  function openWhatIsWrong() {
    const wrongIds = isList ? draft.answers.filter((answer) => hasAnswerError(draft, answer)).map(({ id }) => id) : []
    if (wrongIds.length > 0) openIds = isPhone.current ? [wrongIds[0]] : [...new Set([...openIds, ...wrongIds])]
    if (hasOthersError(draft)) isAdvancedOpen = true
    return Boolean(wrongField || wrongIds.length > 0 || (newZone && !unlisted))
  }

  // Returns whether someone else has changed the name.
  async function showConflict(error: unknown) {
    if (!(error instanceof ApiError) || error.code !== 'version_mismatch') return false
    theirs = await getName(name)
    isDeleting = false
    // "Undo" is about the list that is no longer shown.
    toasts.shown = undefined
    await tick()
    focusPageTitle()
    return true
  }

  function finish(text: string) {
    save = { kind: 'saved' }
    closeTo(zoneHref)
    showToast({ text })
  }

  async function remove() {
    try {
      await deleteName(name, base!.version)
      isDeleting = false
      finish(`Deleted ${name}.`)
    } catch (error) {
      if (!(await showConflict(error))) deleteError = describeRefusal(error).save.text
    }
  }

  async function goOnWith(version: Draft) {
    draft = version
    isList = needsList(version)
    base = theirs
    unchanged = JSON.stringify(makeBody(readDraft(theirs!, known)))
    theirs = undefined
    save = undefined
    isChecked = false
    await tick()
    focusPageTitle()
  }
</script>

{#snippet summary()}
  <Summary
    {name}
    {draft}
    {newZone}
    isMadeSame={base !== undefined && hasDifferentOthers(base)}
    neverUsed={check?.neverUsed.map(({ id }) => id) ?? []}
    problem={wrongField &&
      `Nothing can be saved until “${wrongField.title}” is ${wrongField.isEmpty ? 'filled in' : 'corrected'}.`}
  />
{/snippet}
{#snippet nameHint()}
  {#if zone}In the zone <code>{zone.name}</code>.{:else}The full name, such as <code>nas.home.example.com</code>.{/if}
{/snippet}
{#snippet tryIt()}<TryIt bind:client {clientError} answers={draft.answers} {check} />{/snippet}

<Page
  title={base?.name ?? 'Add name'}
  isName={Boolean(base)}
  description={draft.answers.length > 1 && !theirs
    ? 'minidns reads the answers from the top and uses the first one that fits the client.'
    : undefined}
  parents={[
    { text: 'Local DNS', href: '/local-dns' },
    ...(zoneName ? [{ text: zoneName, href: zoneHref, isName: true }] : []),
  ]}
>
  {#if theirs}
    <Conflict
      mine={draft}
      theirs={readDraft(theirs, known)}
      changedBy={theirs.changedBy}
      changedAt={theirs.changedAt}
      {zoneTtl}
      onChoose={goOnWith}
    />
  {:else}
    {#if isLocked}<ConflictNote noun="name" />{/if}
    <div class={{ columns: isList }}>
      <Form
        submitText={base ? 'Save' : 'Add name'}
        isWide={isList}
        onSubmit={submit}
        onCancel={() => closeTo(zoneHref)}
        disabled={isLocked && 'Choose which version to keep first.'}
        other={base && { text: 'Delete name', disabled: isLocked, onChoose: () => (isDeleting = true) }}
        save={save ?? (base && hasChanges ? { kind: 'changed' } : undefined)}
        summary={isLocked ? undefined : summary}
      >
        {#if !base}
          <TextField
            label="Name"
            isName
            bind:value={typedName}
            hint={nameHint}
            error={isChecked ? nameError : undefined}
          />
        {/if}
        {#if newZone !== undefined}
          <p class="secondary">
            There is no zone for this name yet, so one is made with it. A zone is a domain whose names you list
            yourself.
          </p>
          <ZoneFields
            bind:name={() => typedZone ?? newZone, (typed) => (typedZone = typed)}
            bind:unlisted
            nameError={isChecked ? newZoneError : undefined}
            {isChecked}
          />
        {/if}
        {#if isList}
          <AnswerList
            bind:this={list}
            bind:answers={draft.answers}
            bind:openIds
            others={draft.others}
            {known}
            {check}
            {isChecked}
          />
        {:else}
          <TextField
            label="Points to"
            isName
            bind:value={() => getPointsTo(last), (typed) => setPointsTo(last, typed)}
            hint="Addresses, or one other name to make an alias."
            error={isChecked ? getValueError(last, draft.others) : undefined}
          />
          <div><Button look="link" onclick={answerDifferently}>Answer differently for some clients</Button></div>
        {/if}
        <div>
          <Advanced bind:draft bind:isOpen={isAdvancedOpen} {zoneTtl} {isChecked} />
          {#if isList && isPhone.current}
            <Disclosure title="Try it" summary={tried}>{@render tryIt()}</Disclosure>
          {/if}
        </div>
      </Form>
      {#if isList && !isPhone.current}<Section title="Try it">{@render tryIt()}</Section>{/if}
    </div>
  {/if}
</Page>

{#if isDeleting}
  <Dialog
    title="Delete {name}?"
    action={{ text: 'Delete name', onChoose: remove }}
    error={deleteError}
    onCancel={() => (isDeleting = false)}
  >
    <p>
      {#if zone?.unlisted === 'forward'}Devices that ask for it will get the public answer, if there is one.
      {:else}Devices that ask for it will be told that it does not exist.{/if}
    </p>
  </Dialog>
{/if}
