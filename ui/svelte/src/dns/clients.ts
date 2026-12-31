import type { Chip } from '../ui/Combobox.svelte'

export type Client =
  | { kind: 'group'; id: string; name: string }
  // A device, an address or a range.
  | { kind: 'address'; prefix: string; name?: string }
  // Made by the page when it saves.
  | { kind: 'new group'; name: string; prefixes: string[] }

export interface KnownClients {
  groups: { id: string; name: string; prefixes: string[]; deviceCount: number }[]
  // The one seen last comes first.
  devices: { name?: string; address: string; lastSeen: string }[]
}

export function getClientChip(client: Client): Chip {
  if (client.kind === 'group') return { id: `group ${client.id}`, text: client.name }
  if (client.kind === 'new group') return { id: `new group ${client.name}`, text: client.name }
  return { id: client.prefix, text: client.name ?? client.prefix, isName: !client.name }
}
