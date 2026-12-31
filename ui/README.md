# ui

The minidns web UI, written in Svelte 5 with TypeScript and plain CSS.
[ADR 0001](../docs/adr/0001-svelte-for-the-web-ui.md) says why.

- `svelte/`: the UI. So far it is the dashboard with example data, not connected to the server.
- `chakra/`: the same dashboard in React and Chakra UI, built for the comparison and not developed further.

Run these from `ui/svelte/`:

```sh
npm ci
npm run dev     # Serve it for development.
npm run check   # Check the types.
npm run build   # Build it into dist/.
npm test        # Test the components in Chromium and WebKit.
```

`src/ui/` has the shared components with the colours and sizes of the design, and `src/dns/` those that know
about clients and queries. [The plan](../docs/agent-plans/2026-12-31-001-ui-components.md) says what each is
for. `src/shell/` is around every page, and `src/pages/` has one folder for each page.

The **gallery** shows every component with its states. `npm run dev` serves it at
<http://127.0.0.1:5301/gallery/>. It is not part of the build.
<http://127.0.0.1:5301/gallery/?page=blocklists> is a whole page made of them.

The tests in `tests/` run against the gallery, on port 5310. Their browsers are installed once with
`npx playwright install chromium webkit firefox`. `npm run test:firefox` runs them in Firefox.

- The tests do not start while something else uses port 5310.
- On a Mac without `~/Library/Application Support/Firefox`, Firefox does not start in the tests. Create the
  folder, or set `CFFIXED_USER_HOME` to a folder that has it.
