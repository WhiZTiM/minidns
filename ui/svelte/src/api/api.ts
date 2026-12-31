import type { Save } from '../ui/types'

// What every file here uses. For now they read and change example data in memory. Requests to the server will
// replace that, and the pages stay as they are.

export class ApiError extends Error {
  // The code of the API, such as "no_primary". The message is a sentence for the page.
  code: string
  // For "validation_failed": what is wrong with each field.
  fields: Record<string, string>

  constructor(code: string, message: string, fields: Record<string, string> = {}) {
    super(message)
    this.code = code
    this.fields = fields
  }
}

// describeRefusal is for the form that could not be saved. Other errors are faults of the UI.
export function describeRefusal(error: unknown): { save: Save; fields: Record<string, string> } {
  if (!(error instanceof ApiError)) throw error
  return { save: { kind: 'refused', text: error.message }, fields: error.fields }
}

// Chosen in the address when the UI is opened, such as /blocklists?state=empty, so that each state can be looked at.
// These work on every page: "loading", "failed" and "no-primary", which refuses every change. The others belong to
// the example data of a page.
const chosenState = new URLSearchParams(location.search).get('state')

// Whose queries arrive first at a new installation. Setup and "first-query" get those of a device, "only-router" those
// that a router passes on, and "fresh" gets none.
export const firstQueriesFrom = getFirstClient()
export const exampleState = firstQueriesFrom ? 'fresh' : chosenState

function getFirstClient() {
  if (chosenState === 'only-router') return 'router'
  return chosenState === 'first-query' || location.pathname.startsWith('/setup') ? 'device' : undefined
}

export async function answerRead<Data>(data: Data): Promise<Data> {
  await wait(40)
  if (exampleState === 'loading') await new Promise(() => {})
  if (exampleState === 'failed') throw new ApiError('node_unreachable', 'pi-1 does not answer.')
  // A copy, as from a server.
  return structuredClone(data)
}

// Wait for it before the example data is changed.
export async function confirmWrite() {
  await wait(300)
  if (exampleState === 'no-primary') {
    throw new ApiError('no_primary', 'Not saved. The cluster is choosing a primary. Try again in a few seconds.')
  }
}

function wait(milliseconds: number) {
  return new Promise((resolve) => setTimeout(resolve, milliseconds))
}
