<script lang="ts">
  import CopyText from '../../ui/CopyText.svelte'
  import Disclosure from '../../ui/Disclosure.svelte'
  import Section from '../../ui/Section.svelte'
  import { resolve, type Description, type Media } from './description'
  import Field from './Field.svelte'
  import Markdown from './Markdown.svelte'
  import Method from './Method.svelte'
  import {
    describeSecurity,
    getParameterKey,
    readBody,
    readParameters,
    readResponses,
    type ListedOperation,
  } from './operations'
  import { findAddress } from './request'
  import RequestConsole from './RequestConsole.svelte'
  import { makeExample } from './schema'
  import SchemaFields from './SchemaFields.svelte'

  let { description, operation }: { description: Description; operation: ListedOperation } = $props()

  const parameters = $derived(readParameters(description, operation))
  const body = $derived(readBody(description, operation))
  const responses = $derived(readResponses(description, operation))
  const security = $derived(describeSecurity(description, operation))

  let isTrying = $state(false)

  function getExamples({ examples, schema }: Media) {
    const written = Object.entries(examples ?? {}).map(([name, { summary, value }]) => ({
      title: summary ?? name,
      value,
    }))
    return written.length > 0 || !schema ? written : [{ title: 'Example', value: makeExample(description, schema) }]
  }
</script>

{#snippet content(media: Media)}
  {#if media.schema}<SchemaFields {description} schema={media.schema} />{/if}
  {#each getExamples(media) as { title, value } (title)}
    <div class="code"><CopyText label={title} text={JSON.stringify(value, null, 2)} /></div>
  {/each}
{/snippet}

<p><code><Method method={operation.method} /> {description.servers?.[0]?.url}{operation.path}</code></p>
{#if operation.isPlanned}<p class="secondary">The server does not have this yet.</p>{/if}
{#if operation.operation.description}
  <div class="lines"><Markdown text={operation.operation.description} /></div>
{/if}
<p class="small secondary">{security ? `Needs ${security}.` : 'Needs no signing in.'}</p>

{#if parameters.length > 0}
  <Section title="Parameters">
    <ul class="parameters">
      {#each parameters as parameter (getParameterKey(parameter))}
        <Field
          {description}
          name={parameter.name}
          schema={parameter.schema ?? {}}
          place={parameter.in}
          isOptional={!parameter.required}
          text={parameter.description}
        />
      {/each}
    </ul>
  </Section>
{/if}

{#if body}
  <Section title={body.isRequired ? 'Body' : 'Body, optional'}>
    <div class="related">
      {#if body.description}<div class="lines"><Markdown text={body.description} /></div>{/if}
      {@render content(body.media)}
    </div>
  </Section>
{/if}

<Section title="Answers">
  {#each responses as [status, response] (status)}
    <Disclosure title={status} summary={(response.description ?? '').replace(/[`*]/g, '')}>
      <div class="related">
        {#if response.headers}
          <ul class="parameters">
            {#each Object.entries(response.headers) as [name, header] (name)}
              {const found = $derived(resolve(description, header))}
              <Field {description} {name} schema={found.schema ?? {}} place="header" text={found.description} />
            {/each}
          </ul>
        {/if}
        {#each Object.values(response.content ?? {}) as media}{@render content(media)}{:else}
          <p class="small secondary">Without a body.</p>
        {/each}
      </div>
    </Disclosure>
  {/each}
</Section>

{#if !operation.isPlanned && findAddress(description, operation.path)}
  <Disclosure title="Try it" summary="Sends a real request to this server" bind:isOpen={isTrying}>
    {#if isTrying}
      <RequestConsole
        {description}
        {operation}
        {parameters}
        {body}
        example={body && getExamples(body.media)[0]?.value}
      />
    {/if}
  </Disclosure>
{/if}

<style>
  .parameters {
    border-left: 1px solid var(--line);
  }

  .code :global(code) {
    white-space: pre-wrap;
  }
</style>
