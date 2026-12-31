import { getRootUser } from './setup'

export type Role = 'viewer' | 'editor' | 'admin' | 'root'

export interface Me {
  name: string
  role: Role
  // The device with the browser.
  device: { name: string; address: string }
}

const roles: Role[] = ['viewer', 'editor', 'admin', 'root']
const exampleNames: Record<Role, string> = { viewer: 'kim', editor: 'lee', admin: 'sam', root: 'ada' }

// Chosen in the address when the UI is opened, such as /cluster?as=viewer.
export const exampleRole = roles.find((role) => role === new URLSearchParams(location.search).get('as')) ?? 'root'

let role: Role = exampleRole

// For the example data of the users.
export function changeExampleRole(next: Role) {
  role = next
}

export async function getMe(): Promise<Me> {
  const device = { name: 'Office laptop', address: '192.0.2.22' }
  return { name: getRootUser() ?? exampleNames[exampleRole], role, device }
}

// Each role can also do what those before it can.
export function isAtLeast(me: Me, role: Role) {
  return roles.indexOf(me.role) >= roles.indexOf(role)
}
