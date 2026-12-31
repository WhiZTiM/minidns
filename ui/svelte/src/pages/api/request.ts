import { mediaType, type Description, type Parameter } from './description'
import { getParameterKey, type ListedOperation } from './operations'

export const keyHeader = 'Idempotency-Key'

// The key of the body among the problems. That of a parameter has two words.
export const bodyField = 'body'

interface Draft {
  description: Description
  operation: ListedOperation
  parameters: Parameter[]
  // What was typed, by the key of the parameter. An empty one is not sent.
  values: Record<string, string>
  // Undefined if the operation takes none.
  body?: { text: string; isRequired: boolean }
}

export interface Answer {
  title: string
  isGood: boolean
  // Undefined if the server did not answer.
  status?: number
  headers?: string
  text?: string
  isCut?: boolean
}

// More would only make the page slow.
const shownBytes = 200_000

// prepareRequest checks what was typed and returns the request, or what is wrong with each field.
export function prepareRequest(draft: Draft): { problems: Record<string, string>; url: URL; init: RequestInit } {
  const problems: Record<string, string> = {}
  const headers = new Headers()
  const query = new URLSearchParams()
  const { description, operation, parameters, values, body } = draft
  let path = operation.path

  for (const parameter of parameters) {
    const { name, in: place, required } = parameter
    const key = getParameterKey(parameter)
    const value = values[key] ?? ''
    if (!value) {
      if (required || place === 'path') problems[key] = 'This is needed.'
    } else if (place === 'path') {
      // A browser reads them as steps in the path, also when they are encoded, and would ask for another address.
      if (value === '.' || value === '..') problems[key] = 'This cannot be a part of an address.'
      path = path.replaceAll(`{${name}}`, () => encodeText(value))
    } else if (place === 'query') {
      query.set(name, value)
    } else {
      try {
        headers.set(name, value)
      } catch {
        problems[key] = 'A header cannot have these characters.'
      }
    }
  }

  if (body?.text.trim()) {
    headers.set('Content-Type', mediaType)
    try {
      JSON.parse(body.text)
    } catch (error) {
      problems[bodyField] = `This is not JSON. ${(error as Error).message}`
    }
  } else if (body?.isRequired) {
    problems[bodyField] = 'This is needed.'
  }

  const url = findAddress(description, path)
  if (!url) throw new Error('This request would go to another server.')
  url.search = query.toString()
  return {
    problems,
    url,
    init: {
      method: operation.method,
      headers,
      body: body?.text.trim() ? body.text : undefined,
      cache: 'no-store',
      credentials: 'same-origin',
      redirect: 'error',
    },
  }
}

// findAddress returns undefined for an address on another server. The session is only for this one.
export function findAddress(description: Description, path: string) {
  const address = (description.servers?.[0]?.url ?? '').replace(/\/$/, '') + path
  const url = URL.canParse(address, location.origin) ? new URL(address, location.origin) : undefined
  return url?.origin === location.origin ? url : undefined
}

// Half of a surrogate pair cannot be encoded.
function encodeText(text: string) {
  return encodeURIComponent(text.toWellFormed())
}

export async function sendRequest(url: URL, init: RequestInit): Promise<Answer> {
  const began = performance.now()
  try {
    const response = await fetch(url, init)
    const { text, isCut } = await readStart(response)
    const words = `${response.status} ${response.statusText}`.trim()
    return {
      title: `${words}, after ${Math.round(performance.now() - began)} ms`,
      isGood: response.status < 400,
      status: response.status,
      headers: [...response.headers].map(([name, value]) => `${name}: ${value}`).join('\n'),
      text: isCut ? text : indent(text),
      isCut,
    }
  } catch {
    return {
      title: 'No answer. The server could not be reached, stopped halfway, or sent the request elsewhere.',
      isGood: false,
    }
  }
}

async function readStart(response: globalThis.Response) {
  const decoder = new TextDecoder()
  const reader = response.body?.getReader()
  let text = ''
  let size = 0
  while (reader) {
    const { done, value } = await reader.read()
    if (done) break
    text += decoder.decode(value.subarray(0, shownBytes - size), { stream: true })
    size += value.length
    if (size > shownBytes) {
      await reader.cancel()
      return { text, isCut: true }
    }
  }
  return { text: text + decoder.decode(), isCut: false }
}

function indent(text: string) {
  try {
    return JSON.stringify(JSON.parse(text), null, 2)
  } catch {
    return text
  }
}

// makeKey does not use crypto.randomUUID, which a browser has only with HTTPS and on localhost.
export function makeKey() {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, '0')).join('')
}
