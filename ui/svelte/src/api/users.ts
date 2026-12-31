import { checkPassword } from '../password'
import { answerRead, ApiError, confirmWrite } from './api'
import { changeExampleRole, exampleRole, getMe, type Role } from './session'

export interface User {
  name: string
  role: Role
  // Left out if never.
  lastSignIn?: number
}

export interface Token {
  id: string
  name: string
  // It can do what this user can, but no more than its own role.
  user: string
  role: Role
  // Left out if never.
  expiresAt?: number
  lastUsed?: number
}

const hour = 60 * 60_000
const openedAt = Date.now()

let users: User[] = [
  { name: 'ada', role: 'root', lastSignIn: openedAt - hour / 2 },
  { name: 'sam', role: exampleRole === 'admin' ? 'admin' : 'root', lastSignIn: openedAt - 72 * hour },
  { name: 'lee', role: 'editor', lastSignIn: openedAt - 26 * hour },
  { name: 'kim', role: 'viewer' },
]

let tokens: Token[] = [
  {
    id: 'home',
    name: 'home automation',
    user: 'lee',
    role: 'editor',
    expiresAt: openedAt + 90 * 24 * hour,
    lastUsed: openedAt - 72 * hour,
  },
]

export async function getUsers(): Promise<User[]> {
  return answerRead(users)
}

export async function getTokens(): Promise<Token[]> {
  return answerRead(tokens)
}

export async function addUser({ name, role, password }: { name: string; role: Role; password: string }) {
  await confirmWrite()
  const fields: Record<string, string> = {}
  if (!name) fields.name = 'Type a name.'
  else if (users.some((user) => user.name === name)) fields.name = 'This user exists already.'
  const passwordProblem = checkPassword(password)
  if (passwordProblem) fields.password = passwordProblem
  refuse(fields)
  users = [...users, { name, role }]
}

// The password is left out if it stays as it is.
export async function saveUser(name: string, { role, password }: { role: Role; password?: string }) {
  await confirmWrite()
  const passwordProblem = password !== undefined && checkPassword(password)
  if (passwordProblem) refuse({ password: passwordProblem })
  users = users.map((user) => (user.name === name ? { ...user, role } : user))
  if (name === (await getMe()).name) changeExampleRole(role)
}

export async function deleteUser(name: string) {
  await confirmWrite()
  users = users.filter((user) => user.name !== name)
  tokens = tokens.filter((token) => token.user !== name)
}

export async function changePassword(current: string, next: string) {
  await confirmWrite()
  const fields: Record<string, string> = {}
  if (!current) fields.current = 'Type the password that you use now.'
  const nextProblem = checkPassword(next)
  if (nextProblem) fields.next = nextProblem
  refuse(fields)
}

// addToken returns the token. It cannot be read again.
export async function addToken({ name, role, days }: { name: string; role: Role; days?: number }): Promise<string> {
  await confirmWrite()
  if (!name) refuse({ name: 'Type a name.' })
  const { name: user } = await getMe()
  const expiresAt = days && Date.now() + days * 24 * hour
  tokens = [{ id: String(Date.now()), name, user, role, expiresAt }, ...tokens]
  return 'mdns_EXAMPLE_7Jq2mW9xT4bVc8RkYp3HsLz6'
}

export async function revokeToken(id: string) {
  await confirmWrite()
  tokens = tokens.filter((token) => token.id !== id)
}

function refuse(fields: Record<string, string>) {
  if (Object.keys(fields).length > 0) throw new ApiError('validation_failed', 'Not saved.', fields)
}
