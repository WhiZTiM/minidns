import type { Me, Role } from '../../api/session'
import { isAtLeast } from '../../api/session'

export const roles: { value: Role; text: string; hint: string; short: string }[] = [
  {
    value: 'viewer',
    text: 'Viewer',
    hint: 'Can look at names, statistics and health.',
    short: 'can look, not change',
  },
  {
    value: 'editor',
    text: 'Editor',
    hint: 'Can also change names, client groups and blocklists.',
    short: 'names, client groups and blocklists',
  },
  {
    value: 'admin',
    text: 'Admin',
    hint: 'Can also change upstreams, routing rules, settings and users.',
    short: 'everything but the cluster and the admins',
  },
  {
    value: 'root',
    text: 'Root',
    hint: 'Can also change the cluster and the admins.',
    short: 'everything, the cluster included',
  },
]

export function findRole(role: Role) {
  return roles.find((other) => other.value === role)!
}

// canGrant says whether a person may give a role to someone, and change a user who has it.
export function canGrant(me: Me, role: Role) {
  return isAtLeast(me, 'root') || role === 'viewer' || role === 'editor'
}
