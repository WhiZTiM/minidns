import type { GroupSettings } from '../../api/clientGroups'
import type { Client } from '../../dns/clients'
import { FormState } from '../../formState.svelte'

export interface GroupValues {
  name: string
  // Without groups.
  clients: Client[]
}

export function makeGroupForm(name = '', clients: Client[] = []) {
  return new FormState<GroupValues>({ name, clients })
}

export function getPrefixes({ clients }: GroupValues) {
  return clients.flatMap((client) => (client.kind === 'address' ? [client.prefix] : []))
}

export function readSettings(values: GroupValues): GroupSettings {
  return { name: values.name.trim(), prefixes: getPrefixes(values) }
}
