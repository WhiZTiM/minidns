<script lang="ts">
  import type { Token } from '../../api/users'

  let { token }: { token: Token } = $props()
</script>

<code>{token.user}</code> <span class="secondary">as {token.role === 'viewer' ? 'a' : 'an'} {token.role}</span>
