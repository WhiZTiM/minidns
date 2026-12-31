<!-- A parameter, a header or a field of an object. What lies inside it is drawn when it is opened. -->
<script lang="ts">
  import type { Description, Schema } from './description'
  import Markdown from './Markdown.svelte'
  import SchemaFields from './SchemaFields.svelte'
  import SchemaPart from './SchemaPart.svelte'
  import { describeType, flatten, getEntry, hasFields, listLimits } from './schema'

  interface Props {
    description: Description
    name: string
    schema: Schema
    // Where it is sent: "path".
    place?: string
    isOptional?: boolean
    // In place of the text of the schema.
    text?: string
  }
  let { description, name, schema, place, isOptional, text }: Props = $props()

  const flat = $derived(flatten(description, schema))
  const entry = $derived(getEntry(description, schema))
  // A list of words has its words and their limits in the entry.
  const choices = $derived(flat.enum ?? (flat.items ? entry.enum : undefined))
  const about = $derived(text ?? flat.description)
</script>

<li>
  <div class="head">
    <code><strong>{name}</strong></code>
    <span class="secondary">{describeType(description, schema)}</span>
    {#if place}<span class="caption">{place}</span>{/if}
    {#if isOptional}<span class="caption">optional</span>{/if}
    {#each listLimits(flat) as limit}<span class="small caption">{limit}</span>{/each}
  </div>
  {#if about}<div class="small"><Markdown text={about} /></div>{/if}
  {#if choices}
    <p class="small">
      One of {#each choices as choice, index}{index > 0 ? ', ' : ''}<code>{String(choice)}</code>{/each}
    </p>
  {/if}
  {#if hasFields(entry)}
    <SchemaPart title={flat.items ? 'Each entry' : 'Fields'} label="{flat.items ? 'Each entry' : 'Fields'} of {name}">
      <SchemaFields {description} {schema} isTextLeftOut={!flat.items} />
    </SchemaPart>
  {/if}
</li>

<style>
  li {
    padding: 6px 0 6px 12px;
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 2px 10px;
    overflow-wrap: anywhere;
  }
</style>
