import { expect, test } from '@playwright/test'
import { readFileSync } from 'node:fs'
import {
  findUnsupported,
  isDescription,
  keywords,
  resolve,
  type Description,
  type Schema,
} from '../src/pages/api/description'
import { getParameterKey, groupOperations, listOperations, readParameters } from '../src/pages/api/operations'
import { describeType, flatten, listLimits, makeExample } from '../src/pages/api/schema'

function read(path: string): Description {
  return JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))
}
const example = read('./api-description.json')

function describe(parts: Partial<Description>): Description {
  return { openapi: '3.1.0', info: { title: 'Test', version: '1' }, paths: {}, ...parts }
}
function withSchemas(schemas: Record<string, unknown>) {
  return describe({ components: { schemas: schemas as Record<string, Schema> } })
}
const refer = (name: string) => ({ $ref: `#/components/schemas/${name}` })

test('the page shows everything that the description of the server uses', () => {
  const description = read('../../../app/api/openapi.gen.json')
  expect(isDescription(description)).toBe(true)
  // Add the keyword to src/pages/api/description.ts and show it on the page, or write the description without it.
  expect(findUnsupported(description)).toEqual([])
})

test('the example uses only what the page shows, and every keyword of a schema', () => {
  expect(findUnsupported(example)).toEqual([])
  const used = new Set<string>()
  JSON.stringify(example, (key, value) => (used.add(key), value))
  expect(Object.keys(keywords.schema).filter((keyword) => !used.has(keyword))).toEqual([])
})

test('what the page cannot show is found, with its place', () => {
  const description = describe({
    paths: {
      '/names': {
        get: {
          description: 'See [the guide](https://example.com).',
          callbacks: {},
          parameters: [{ name: 'a', in: 'cookie', schema: { type: 'string', not: {} } }],
          responses: { 200: { description: 'Done.', content: { 'text/csv': {} } } },
        },
        head: {},
      },
    } as unknown as Description['paths'],
    components: {
      schemas: {
        Lost: { properties: { anyOf: { anyOf: [] }, gone: refer('Gone') } } as unknown as Schema,
        Twice: { allOf: [{ oneOf: [] }, { oneOf: [] }] },
      },
    },
  })
  expect(findUnsupported(description)).toEqual([
    'paths./names.get.description (Markdown)',
    'paths./names.get.callbacks',
    'paths./names.get.parameters.0.in (cookie)',
    'paths./names.get.parameters.0.schema.not',
    'paths./names.get.responses.200.content.text/csv',
    'paths./names.head',
    'components.schemas.Lost.properties.anyOf.anyOf',
    'components.schemas.Lost.properties.gone.$ref',
    'components.schemas.Twice.allOf (more than one oneOf)',
  ])
})

test('anything else than an OpenAPI 3.1 description is refused', () => {
  const wrong: unknown[] = [null, [], 'text', {}, { openapi: '3.1.0' }]
  wrong.push({ ...example, openapi: '3.0.3' }, { ...example, openapi: 3.1 })
  wrong.push({ ...example, paths: { '/x': null } }, { ...example, paths: { '/x': { get: 'text' } } })
  for (const value of wrong) expect(isDescription(value), JSON.stringify(value)?.slice(0, 50)).toBe(false)
  expect(isDescription(describe({}))).toBe(true)
})

test('a reference that leads nowhere, or round in a circle, is an error', () => {
  const description = withSchemas({ A: refer('B'), B: refer('A') })
  const wrong = ['#/components/schemas/A', '#/components/schemas/C', '#/constructor', 'https://example.com/x.json']
  for (const $ref of wrong) {
    expect(() => resolve(description, { $ref }), $ref).toThrow('leads nowhere')
  }
})

test('a schema that has itself inside does not hang the page', () => {
  const description = withSchemas({
    Tree: {
      type: 'object',
      properties: { name: { type: 'string' }, children: { type: 'array', items: refer('Tree') } },
    },
    Itself: { allOf: [refer('Itself')] },
    Lists: { type: 'array', items: refer('Lists') },
    Either: { oneOf: [refer('Either')] },
    // Each has the next one ten times, which makes a million of the last.
    ...Object.fromEntries(
      Array.from({ length: 7 }, (_, index) => [
        `Wide${index}`,
        {
          type: 'object',
          properties: Object.fromEntries(
            Array.from({ length: 10 }, (_, name) => [`f${name}`, refer(`Wide${index + 1}`)]),
          ),
        },
      ]),
    ),
    Wide7: { type: 'string' },
  })
  expect(makeExample(description, refer('Tree'))).toEqual({ name: 'string', children: [] })
  expect(() => flatten(description, refer('Itself'))).toThrow('itself')
  expect(describeType(description, refer('Lists'))).toContain('list of list')
  expect(makeExample(description, refer('Lists'))).toEqual([])
  expect(makeExample(description, refer('Either'))).toBeNull()
  expect(JSON.stringify(makeExample(description, refer('Wide0'))).length).toBeLessThan(50_000)
})

test('a schema is said in words', () => {
  const cases: [Schema, string, string[]][] = [
    [{ type: ['string', 'null'], maxLength: 5 }, 'string or null', ['at most 5 characters']],
    [{ type: 'array', minItems: 1, items: { type: 'integer' } }, 'list of integer', ['at least 1 entries']],
    [{ type: 'integer', minimum: 0, maximum: 9, default: 0 }, 'integer', ['0 to 9', 'default 0']],
    [{ const: 'block' }, '"block"', []],
    [{}, 'anything', []],
  ]
  for (const [schema, type, limits] of cases) {
    expect(describeType(example, schema)).toBe(type)
    expect(listLimits(schema)).toEqual(limits)
  }
})

test('operations without a tag or an ID are listed too', () => {
  const description = describe({ tags: [{ name: 'Names' }], paths: { '/a/{b}': { get: {}, put: { tags: ['New'] } } } })
  const groups = groupOperations(description, listOperations(description))
  expect(groups.map((group) => [group.title, group.rows.map((row) => row.id)])).toEqual([
    ['Other', ['get-a-b-']],
    ['New', ['put-a-b-']],
  ])
})

test('a parameter of an operation takes the place of the one of its path', () => {
  const description = describe({
    paths: {
      '/a': {
        parameters: [{ name: 'x', in: 'query', description: 'old' }],
        get: { parameters: [{ name: 'x', in: 'query', description: 'new' }, { name: 'x', in: 'header' }] },
      },
    },
  })
  const parameters = readParameters(description, listOperations(description)[0])
  expect(parameters.map(getParameterKey)).toEqual(['query x', 'header x'])
  expect(parameters[0].description).toBe('new')
})
