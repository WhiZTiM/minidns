<!-- What a schema has inside: its fields, and the shapes of a union. For a list it is what each entry has. -->
<script lang="ts">
  import type { Description, Schema } from './description'
  import Field from './Field.svelte'
  import Markdown from './Markdown.svelte'
  import SchemaFields from './SchemaFields.svelte'
  import SchemaPart from './SchemaPart.svelte'
  import { describeType, flatten, getEntry, hasFields, listLimits } from './schema'

  interface Props {
    description: Description
    schema: Schema
    // It stands above already.
    isTextLeftOut?: boolean
  }
  let { description, schema, isTextLeftOut }: Props = $props()

  const flat = $derived(getEntry(description, schema))
  const fields = $derived(Object.entries(flat.properties ?? {}))
  const shapes = $derived(flat.oneOf?.map((shape) => flatten(description, shape)) ?? [])
  const isList = $derived(flatten(description, schema).items !== undefined)

  function nameShape(shape: Schema, index: number) {
    const chooser = flat.discriminator?.propertyName
    const value = chooser && shape.properties?.[chooser]?.const
    return value ? `${chooser}: ${value}` : (shape.title ?? `Shape ${index + 1}`)
  }
</script>

{#if flat.description && !isTextLeftOut}<div class="small"><Markdown text={flat.description} /></div>{/if}
{#if !hasFields(flat)}
  <p class="small secondary">
    {isList ? 'A list of ' : ''}{[describeType(description, flat), ...listLimits(flat)].join(', ')}
  </p>
{/if}
{#if fields.length > 0 || flat.additionalProperties !== undefined}
  <ul>
    {#each fields as [name, field] (name)}
      <Field {description} {name} schema={field} isOptional={!flat.required?.includes(name)} />
    {/each}
    {#if typeof flat.additionalProperties === 'object'}
      <Field {description} name="any other name" schema={flat.additionalProperties} isOptional />
    {:else if flat.additionalProperties !== undefined}
      <li class="small caption">{flat.additionalProperties ? 'Other fields are possible.' : 'No other fields.'}</li>
    {/if}
  </ul>
{/if}
{#if shapes.length > 0}
  <p class="small secondary">{fields.length > 0 ? 'And one of these:' : 'One of these:'}</p>
  <ul>
    {#each shapes as shape, index}
      {const name = $derived(nameShape(shape, index))}
      <li>
        {#if hasFields(shape)}
          <SchemaPart title={name} label={name}><SchemaFields {description} schema={shape} /></SchemaPart>
        {:else}
          {[describeType(description, shape), ...listLimits(shape)].join(', ')}
        {/if}
      </li>
    {/each}
  </ul>
{/if}

<style>
  ul {
    border-left: 1px solid var(--line);
  }

  li {
    padding: 6px 0 6px 12px;
  }
</style>
