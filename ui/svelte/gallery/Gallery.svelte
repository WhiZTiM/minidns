<script lang="ts">
  import { switchTheme, theme } from '../src/theme.svelte'
  import Button from '../src/ui/Button.svelte'
  import Toasts from '../src/ui/Toasts.svelte'
  import Buttons from './Buttons.svelte'
  import Clients from './Clients.svelte'
  import Fields from './Fields.svelte'
  import Forms from './Forms.svelte'
  import Overlays from './Overlays.svelte'
  import Reading from './Reading.svelte'
  import Specimen from './Specimen.svelte'
  import Tables from './Tables.svelte'
</script>

<main>
  <header>
    <h1 tabindex="-1">Components</h1>
    <Button
      icon={theme.current === 'dark' ? 'sun' : 'moon'}
      look="borderless"
      aria-label="Switch to the {theme.current === 'dark' ? 'light' : 'dark'} theme"
      onclick={switchTheme}
    />
  </header>
  <div class="columns">
    <Buttons />
    <Fields />
    <Forms />
    <Clients />
    <Overlays />
    <Reading />
  </div>
  <Tables />
  <Specimen title="Page">
    <ul class="lines">
      <li><a href="?page=blocklists">Blocklists, a whole page made of the components</a></li>
      <li><a href="?page=zone">Zone: a path, a name as the title, and tabs</a></li>
      <li><a href="?page=query-log">Query log: a choice about the whole page</a></li>
      <li><a href="?page=record-answers">Record: a form that fills its column, with a summary</a></li>
    </ul>
  </Specimen>
</main>
<Toasts />

<style>
  main {
    gap: 48px;
    max-width: 1200px;
    margin: 0 auto;
    padding: 32px 32px 160px;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  h1 {
    font: 600 1.375rem / 1.75rem var(--font-text);
  }

  .columns {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 48px;
    align-items: start;
  }

  @media (width < 768px) {
    main {
      padding-inline: 16px;
    }

    .columns {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
