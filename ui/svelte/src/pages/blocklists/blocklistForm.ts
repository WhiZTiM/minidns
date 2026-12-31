import type { BlocklistSettings } from '../../api/blocklists'
import { FormState } from '../../formState.svelte'

const emptySettings: BlocklistSettings = {
  name: '',
  address: '',
  kind: 'block',
  appliesTo: 'everyone',
  clients: [],
  isUpdatedDaily: true,
  isOn: true,
}

// For the page that adds a list and the drawer that changes one. `saved` may have more than the settings.
export function makeBlocklistForm(saved = emptySettings) {
  const { name, address, kind, appliesTo, clients, isUpdatedDaily, isOn } = saved
  return new FormState<BlocklistSettings>({ name, address, kind, appliesTo, clients, isUpdatedDaily, isOn })
}
