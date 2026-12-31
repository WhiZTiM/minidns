// The parts of OpenAPI 3.1 and JSON Schema that the API reference shows. A keyword is added to a type and to `keywords`
// together, or the types do not fit. A test reads the description of the server with findUnsupported, so that the
// description never says something that the page leaves out.

export interface Schema {
  $ref?: string
  title?: string
  description?: string
  type?: string | string[]
  properties?: Record<string, Schema>
  required?: string[]
  additionalProperties?: boolean | Schema
  items?: Schema
  allOf?: Schema[]
  oneOf?: Schema[]
  discriminator?: { propertyName: string; mapping?: Record<string, string> }
  enum?: unknown[]
  const?: unknown
  default?: unknown
  examples?: unknown[]
  format?: string
  pattern?: string
  minimum?: number
  maximum?: number
  minLength?: number
  maxLength?: number
  minItems?: number
  maxItems?: number
}

export interface Parameter {
  $ref?: string
  name: string
  in: 'path' | 'query' | 'header'
  required?: boolean
  description?: string
  schema?: Schema
  example?: unknown
}

export interface Header {
  $ref?: string
  description?: string
  schema?: Schema
}

export interface Example {
  summary?: string
  value?: unknown
}

export interface Media {
  schema?: Schema
  examples?: Record<string, Example>
}

export interface Body {
  $ref?: string
  description?: string
  required?: boolean
  content?: Record<string, Media>
}

export interface Response {
  $ref?: string
  description?: string
  headers?: Record<string, Header>
  content?: Record<string, Media>
}

export interface SecurityScheme {
  type?: string
  scheme?: string
  in?: string
  name?: string
  description?: string
}

type Security = Record<string, string[]>[]

export interface Operation {
  operationId?: string
  tags?: string[]
  summary?: string
  description?: string
  parameters?: Parameter[]
  requestBody?: Body
  responses?: Record<string, Response>
  security?: Security
  'x-status'?: string
}

type Method = 'get' | 'post' | 'put' | 'patch' | 'delete'

type PathItem = { parameters?: Parameter[] } & Partial<Record<Method, Operation>>

export interface Description {
  openapi: string
  info: { title: string; version: string; description?: string; license?: { name: string; identifier?: string } }
  servers?: { url: string }[]
  security?: Security
  tags?: { name: string; description?: string }[]
  paths: Record<string, PathItem>
  components?: {
    schemas?: Record<string, Schema>
    parameters?: Record<string, Parameter>
    headers?: Record<string, Header>
    requestBodies?: Record<string, Body>
    responses?: Record<string, Response>
    securitySchemes?: Record<string, SecurityScheme>
  }
}

export const methods: Method[] = ['get', 'post', 'put', 'patch', 'delete']

// The only one that the page shows and sends.
export const mediaType = 'application/json'

type Kind = keyof typeof keywords
type Shape =
  // Anything.
  | 'value'
  // Text with the Markdown that Markdown.svelte shows.
  | 'text'
  // One of these.
  | { values: string[] }
  | { one: string }
  | { list: string }
  // With names that the description chooses, or only with these.
  | { named: string; names?: string[] }

type Shapes<Part> = Record<keyof Part, Shape>

const isSupported = { $ref: 'value', description: 'text' } as const

// Exported for the test, which checks that the example has each of them.
export const keywords = {
  description: {
    openapi: 'value',
    info: { one: 'info' },
    servers: { list: 'server' },
    security: 'value',
    tags: { list: 'tag' },
    paths: { named: 'path' },
    components: { one: 'components' },
  } satisfies Shapes<Description>,
  info: { title: 'value', version: 'value', description: 'text', license: { one: 'license' } } satisfies Shapes<
    Required<Description['info']>
  >,
  license: { name: 'value', identifier: 'value' } satisfies Shapes<Required<Required<Description['info']>['license']>>,
  server: { url: 'value' } satisfies Shapes<Required<Description>['servers'][number]>,
  tag: { name: 'value', description: 'text' } satisfies Shapes<Required<Description>['tags'][number]>,
  path: {
    parameters: { list: 'parameter' },
    get: { one: 'operation' },
    post: { one: 'operation' },
    put: { one: 'operation' },
    patch: { one: 'operation' },
    delete: { one: 'operation' },
  } satisfies Shapes<PathItem>,
  operation: {
    operationId: 'value',
    tags: 'value',
    summary: 'value',
    description: 'text',
    parameters: { list: 'parameter' },
    requestBody: { one: 'body' },
    responses: { named: 'response' },
    security: 'value',
    'x-status': { values: ['planned'] },
  } satisfies Shapes<Operation>,
  parameter: {
    ...isSupported,
    name: 'value',
    in: { values: ['path', 'query', 'header'] },
    required: 'value',
    schema: { one: 'schema' },
    example: 'value',
  } satisfies Shapes<Parameter>,
  header: { ...isSupported, schema: { one: 'schema' } } satisfies Shapes<Header>,
  body: { ...isSupported, required: 'value', content: { named: 'media', names: [mediaType] } } satisfies Shapes<Body>,
  response: {
    ...isSupported,
    headers: { named: 'header' },
    content: { named: 'media', names: [mediaType] },
  } satisfies Shapes<Response>,
  media: { schema: { one: 'schema' }, examples: { named: 'example' } } satisfies Shapes<Media>,
  example: { summary: 'value', value: 'value' } satisfies Shapes<Example>,
  securityScheme: {
    type: { values: ['http', 'apiKey'] },
    scheme: { values: ['bearer'] },
    in: { values: ['header', 'cookie'] },
    name: 'value',
    description: 'text',
  } satisfies Shapes<SecurityScheme>,
  components: {
    schemas: { named: 'schema' },
    parameters: { named: 'parameter' },
    headers: { named: 'header' },
    requestBodies: { named: 'body' },
    responses: { named: 'response' },
    securitySchemes: { named: 'securityScheme' },
  } satisfies Shapes<Required<Description>['components']>,
  schema: {
    ...isSupported,
    title: 'value',
    type: 'value',
    properties: { named: 'schema' },
    required: 'value',
    additionalProperties: { one: 'schema' },
    items: { one: 'schema' },
    allOf: { list: 'schema' },
    oneOf: { list: 'schema' },
    discriminator: { one: 'discriminator' },
    enum: 'value',
    const: 'value',
    default: 'value',
    examples: 'value',
    format: 'value',
    pattern: 'value',
    minimum: 'value',
    maximum: 'value',
    minLength: 'value',
    maxLength: 'value',
    minItems: 'value',
    maxItems: 'value',
  } satisfies Shapes<Schema>,
  discriminator: { propertyName: 'value', mapping: 'value' } satisfies Shapes<Required<Schema>['discriminator']>,
}

// Links, headings, quotes, code blocks, tables, numbered lists, lists with "*", and HTML.
const otherMarkdown = /\]\(|^ *(#|>|```|\||\d+\. |\* )|<\/?[a-z]/im

// findUnsupported lists what the page cannot show, each with its place: "paths./dns/records.get.callbacks".
export function findUnsupported(description: Description): string[] {
  const found: string[] = []

  function read(value: unknown, kind: Kind, place: string) {
    // "additionalProperties" may also be true or false.
    if (!isObject(value)) return
    const shapes: Record<string, Shape> = keywords[kind]
    if (kind === 'schema' && Array.isArray(value.allOf) && value.allOf.filter(hasShapes).length > 1) {
      found.push(`${place}.allOf (more than one oneOf)`)
    }
    for (const [name, part] of Object.entries(value)) {
      const partPlace = place ? `${place}.${name}` : name
      if (!Object.hasOwn(shapes, name)) found.push(partPlace)
      else readPart(part, shapes[name], partPlace)
    }
    if (typeof value.$ref === 'string') {
      try {
        resolve(description, value)
      } catch {
        found.push(`${place}.$ref`)
      }
    }
  }

  function hasShapes(part: unknown) {
    try {
      return isObject(part) && 'oneOf' in resolve(description, part)
    } catch {
      return false
    }
  }

  function readPart(part: unknown, shape: Shape, place: string) {
    if (shape === 'value') return
    if (shape === 'text') {
      if (otherMarkdown.test(String(part))) found.push(`${place} (Markdown)`)
    } else if ('values' in shape) {
      if (!shape.values.includes(String(part))) found.push(`${place} (${part})`)
    } else if ('one' in shape) {
      read(part, shape.one as Kind, place)
    } else if ('list' in shape) {
      if (Array.isArray(part)) part.forEach((entry, index) => read(entry, shape.list as Kind, `${place}.${index}`))
    } else if (isObject(part)) {
      for (const [name, entry] of Object.entries(part)) {
        if (shape.names && !shape.names.includes(name)) found.push(`${place}.${name}`)
        else read(entry, shape.named as Kind, `${place}.${name}`)
      }
    }
  }

  read(description, 'description', '')
  return found
}

export function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

// isDescription checks what the list of operations needs. What is wrong inside of one operation is found when it is
// opened.
export function isDescription(value: unknown): value is Description {
  return (
    isObject(value) &&
    typeof value.openapi === 'string' &&
    value.openapi.startsWith('3.1.') &&
    isObject(value.info) &&
    isObject(value.paths) &&
    Object.values(value.paths).every(
      (item) => isObject(item) && methods.every((name) => !item[name] || isObject(item[name])),
    )
  )
}

// resolve follows a "$ref" to another part of the description. What stands beside it takes the place of what it finds.
export function resolve<Part extends object>(description: Description, part: Part & { $ref?: string }): Part {
  let found = part
  for (let steps = 0; found.$ref !== undefined; steps++) {
    const { $ref, ...beside } = found
    const target = $ref.startsWith('#/') && steps < 20 ? findPart(description, $ref.slice(2).split('/')) : undefined
    if (!isObject(target)) throw new Error(`"${$ref}" leads nowhere.`)
    found = { ...target, ...beside } as Part & { $ref?: string }
  }
  return found
}

function findPart(description: Description, names: string[]) {
  let part: unknown = description
  for (const name of names) {
    const key = name.replaceAll('~1', '/').replaceAll('~0', '~')
    if (!isObject(part) || !Object.hasOwn(part, key)) return undefined
    part = part[key]
  }
  return part
}
