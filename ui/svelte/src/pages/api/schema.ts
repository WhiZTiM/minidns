import { isObject, resolve, type Description, type Schema } from './description'

// flatten follows the "$ref" of a schema and joins its allOf into one object. Where two parts have the same keyword,
// the later one counts.
export function flatten(description: Description, schema: Schema, budget = { partsLeft: 200 }): Schema {
  budget.partsLeft -= 1
  if (budget.partsLeft < 0) throw new Error('A schema has itself in its allOf, or too many parts.')
  const { allOf, ...own } = resolve(description, schema)
  if (!allOf) return own
  const parts = [...allOf.map((part) => flatten(description, part, budget)), own]
  return {
    ...Object.assign({}, ...parts),
    properties: joinProperties(parts),
    required: parts.flatMap((part) => part.required ?? []),
  }
}

// Where two parts have the same field, the later one adds to it.
function joinProperties(parts: Schema[]) {
  const joined: Record<string, Schema> = {}
  for (const part of parts) {
    for (const [name, field] of Object.entries(part.properties ?? {})) joined[name] = { ...joined[name], ...field }
  }
  return joined
}

// getEntry returns what a list has in it, also a list of lists. Any other schema is its own entry.
export function getEntry(description: Description, schema: Schema): Schema {
  let entry = flatten(description, schema)
  for (let depth = 0; entry.items && depth < 10; depth++) entry = flatten(description, entry.items)
  return entry
}

export function hasFields({ properties, additionalProperties, oneOf }: Schema) {
  return Boolean(oneOf || typeof additionalProperties === 'object' || Object.keys(properties ?? {}).length > 0)
}

// describeType says it in words: "list of string or null".
export function describeType(description: Description, schema: Schema, depth = 0): string {
  const flat = flatten(description, schema)
  if (flat.const !== undefined) return JSON.stringify(flat.const)
  if (flat.oneOf) return `one of ${flat.oneOf.length} shapes`
  const types = [flat.type ?? (flat.properties ? 'object' : 'anything')].flat()
  const names = types.map((type) => {
    if (type !== 'array') return type
    return flat.items && depth < 5 ? `list of ${describeType(description, flat.items, depth + 1)}` : 'list'
  })
  return names.join(' or ')
}

export function listLimits(schema: Schema): string[] {
  return [
    schema.format,
    describeRange(schema.minimum, schema.maximum, ''),
    describeRange(schema.minLength, schema.maxLength, ' characters'),
    describeRange(schema.minItems, schema.maxItems, ' entries'),
    schema.pattern && `matches ${schema.pattern}`,
    schema.default !== undefined && `default ${JSON.stringify(schema.default)}`,
  ].filter((limit): limit is string => Boolean(limit))
}

function describeRange(least: number | undefined, most: number | undefined, unit: string) {
  if (least === undefined && most === undefined) return undefined
  if (least === undefined) return `at most ${most}${unit}`
  if (most === undefined) return `at least ${least}${unit}`
  return `${least} to ${most}${unit}`
}

// makeExample builds a value that shows the shape of a schema. A schema inside itself is left out, and so is the rest
// of one that is very large.
export function makeExample(description: Description, schema: Schema): unknown {
  let partsLeft = 1000

  function make(part: Schema, outer: string[]): unknown {
    partsLeft -= 1
    if (partsLeft < 0 || (part.$ref && outer.includes(part.$ref))) return undefined
    const within = part.$ref ? [...outer, part.$ref] : outer
    const flat = flatten(description, part)
    if (flat.examples?.length) return flat.examples[0]
    if (flat.const !== undefined) return flat.const
    if (flat.default !== undefined) return flat.default
    if (flat.enum) return flat.enum[0]
    const type = [flat.type ?? 'object'].flat()[0]
    if (flat.oneOf || type === 'object') {
      const fields = Object.entries(flat.properties ?? {}).map(([name, field]) => [name, make(field, within)])
      const own = Object.fromEntries(fields.filter(([, value]) => value !== undefined))
      if (!flat.oneOf) return own
      const chosen = flat.oneOf[0] && make(flat.oneOf[0], within)
      return isObject(chosen) ? { ...own, ...chosen } : chosen
    }
    if (type === 'array') {
      const entry = flat.items && make(flat.items, within)
      return entry === undefined ? [] : [entry]
    }
    if (type === 'integer' || type === 'number') return flat.minimum ?? 0
    if (type === 'boolean') return false
    if (type === 'null') return null
    return flat.format === 'date-time' ? '2026-01-31T12:00:00Z' : 'string'
  }

  return make(schema, []) ?? null
}
