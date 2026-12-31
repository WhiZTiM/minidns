import { isDescription, type Description } from '../pages/api/description'
import { ApiError, answerRead } from './api'

export const descriptionHref = '/api/v1/openapi.json'

// Far more than it has. Only something that is no description is larger.
const mostCharacters = 5_000_000

// getApiDescription is the first read that asks the server. The other files here have example data.
export async function getApiDescription(): Promise<Description> {
  // For ?state=, as on every page.
  await answerRead(undefined)
  let response: Response
  let text: string
  try {
    response = await fetch(descriptionHref)
    text = await response.text()
  } catch {
    throw new ApiError('node_unreachable', 'The server does not answer.')
  }
  if (!response.ok) throw new ApiError('not_found', `The server answered with status ${response.status}.`)
  const description = text.length <= mostCharacters ? readJson(text) : undefined
  if (!isDescription(description)) {
    throw new ApiError('invalid_response', 'What the server sent is not an OpenAPI 3.1 description.')
  }
  return description
}

function readJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}
