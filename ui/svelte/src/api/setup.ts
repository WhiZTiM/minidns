import { checkPassword } from '../password'
import { answerRead, ApiError, confirmWrite } from './api'

export interface SetupInfo {
  // The name of the root user, when there is one.
  rootUser?: string
  // Those that the machine is connected to. Devices in them get answers.
  networks: string[]
  // Of this node.
  address: string
  // The same page, encrypted.
  httpsHref: string
  // What DNS servers the machine used so far.
  currentResolver: string
}

export interface FirstUser {
  code: string
  name: string
  password: string
  // Whether devices with the shared addresses 100.64.0.0/10 get answers too.
  hasSharedAddresses: boolean
}

export interface Join {
  step: 'waiting' | 'copying' | 'done' | 'expired'
  until: number
}

let rootUser: string | undefined
let joinedAt: number | undefined

export async function getSetup(): Promise<SetupInfo> {
  return answerRead({
    rootUser,
    networks: ['192.0.2.0/24', '2001:db8::/64'],
    address: '192.0.2.2',
    httpsHref: 'https://192.0.2.2/setup',
    currentResolver: '192.0.2.1',
  })
}

// createFirstUser also starts the session of the new user. The example keeps nothing but the name.
export async function createFirstUser({ code, name, password }: FirstUser) {
  await confirmWrite()
  const fields: Record<string, string> = { ...checkCode(code) }
  if (!name) fields.name = 'Choose a user name.'
  const passwordProblem = checkPassword(password)
  if (passwordProblem) fields.password = passwordProblem
  refuse(fields)
  rootUser = name
}

// getRootUser is for the example session after setup.
export function getRootUser() {
  return rootUser
}

// joinCluster lets a node of a cluster add this one for 15 minutes. In the example that takes 6 seconds.
export async function joinCluster(code: string) {
  await confirmWrite()
  refuse(checkCode(code))
  joinedAt = Date.now()
}

// getJoin returns nothing while nobody has asked to join.
export async function getJoin(): Promise<Join | null> {
  if (joinedAt === undefined) return answerRead(null)
  const seconds = (Date.now() - joinedAt) / 1000
  const step = seconds < 6 ? 'waiting' : seconds < 9 ? 'copying' : 'done'
  return answerRead({ step, until: joinedAt + 15 * 60_000 })
}

// Every code of the right form is taken, except the one on the mockup of the error.
function checkCode(code: string): Record<string, string> {
  const plain = code.toUpperCase().replace(/[\s-]/g, '')
  if (!plain) return { code: 'Type the setup code first.' }
  if (/^[A-Z0-9]{8}$/.test(plain) && plain !== 'K7QDM2XP') return {}
  const advice = 'minidns prints a new one each time it starts, so use the newest line that says “Setup code”.'
  return { code: `This is not the setup code. ${advice}` }
}

function refuse(fields: Record<string, string>) {
  if (Object.keys(fields).length === 0) return
  throw new ApiError('validation_failed', 'Not saved. Correct the marked fields.', fields)
}
