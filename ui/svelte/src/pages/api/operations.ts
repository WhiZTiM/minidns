import {
  mediaType,
  methods,
  resolve,
  type Description,
  type Media,
  type Operation,
  type Parameter,
  type Response,
} from './description'

// An operation in the list. What it needs from other parts of the description is read when it is opened.
export interface ListedOperation {
  id: string
  method: string
  path: string
  summary: string
  tag: string
  isPlanned: boolean
  operation: Operation
  // Those of its path and its own.
  parameters: Parameter[]
}

export interface OperationGroup {
  title: string
  description?: string
  rows: ListedOperation[]
}

export interface RequestBody {
  description?: string
  isRequired: boolean
  media: Media
}

const otherTag = 'Other'

export function listOperations(description: Description): ListedOperation[] {
  return Object.entries(description.paths).flatMap(([path, item]) =>
    methods.flatMap((method) => {
      const operation = item[method]
      if (!operation) return []
      return {
        id: operation.operationId ?? `${method}${path.replace(/\W+/g, '-')}`,
        method: method.toUpperCase(),
        path,
        summary: operation.summary ?? '',
        tag: operation.tags?.[0] ?? otherTag,
        isPlanned: operation['x-status'] === 'planned',
        operation,
        parameters: [...(item.parameters ?? []), ...(operation.parameters ?? [])],
      }
    }),
  )
}

// groupOperations keeps the order of the tags. An operation with a tag that the description does not list comes after.
export function groupOperations(description: Description, operations: ListedOperation[]): OperationGroup[] {
  const listed = description.tags ?? []
  const names = new Set([...listed.map((tag) => tag.name), ...operations.map((operation) => operation.tag)])
  return [...names]
    .map((name) => ({
      title: name,
      description: listed.find((tag) => tag.name === name)?.description,
      rows: operations.filter((operation) => operation.tag === name),
    }))
    .filter((group) => group.rows.length > 0)
}

// Every word has to be in it.
export function isFound({ method, path, summary, tag }: ListedOperation, words: string) {
  const text = `${method} ${path} ${summary} ${tag}`.toLowerCase()
  return words.toLowerCase().split(/\s+/).every((word) => text.includes(word))
}

// readParameters lets a parameter of the operation take the place of the same one of its path.
export function readParameters(description: Description, { parameters }: ListedOperation): Parameter[] {
  const found = parameters.map((parameter) => resolve(description, parameter))
  return [...new Map(found.map((parameter) => [getParameterKey(parameter), parameter])).values()]
}

// The same name may be in the path and in the query.
export function getParameterKey(parameter: Parameter) {
  return `${parameter.in} ${parameter.name}`
}

export function readBody(description: Description, { operation }: ListedOperation): RequestBody | undefined {
  if (!operation.requestBody) return undefined
  const body = resolve(description, operation.requestBody)
  return { description: body.description, isRequired: body.required ?? false, media: body.content?.[mediaType] ?? {} }
}

export function readResponses(description: Description, { operation }: ListedOperation): [string, Response][] {
  return Object.entries(operation.responses ?? {}).map(([status, response]) => [status, resolve(description, response)])
}

// describeSecurity says who may send the request: "a bearer token, or the cookie session with the header X-CSRF-Token".
export function describeSecurity(description: Description, { operation }: ListedOperation) {
  const ways = operation.security ?? description.security ?? []
  return ways.map((way) => Object.keys(way).map(describeScheme).join(' with ') || 'nothing').join(', or ')

  function describeScheme(name: string) {
    const scheme = description.components?.securitySchemes?.[name]
    if (scheme?.scheme === 'bearer') return 'a bearer token'
    return scheme?.type === 'apiKey' ? `the ${scheme.in} ${scheme.name}` : name
  }
}
