<!-- What uses a group, with links that lead to it. -->
<script lang="ts">
  import type { ClientGroup } from '../../api/clientGroups'
  import { describeUse } from './describe'

  let { group }: { group: ClientGroup } = $props()
</script>

<dl class="facts">
  {#each group.uses as use, index (index)}
    {const { title, isName, href, detail } = $derived(describeUse(use, group.name))}
    <div>
      <dt>{title}</dt>
      <dd>
        <a {href}>{#if isName}<code>{use.name}</code>{:else}{use.name}{/if}</a>{detail}
      </dd>
    </div>
  {/each}
</dl>
