# ui

The minidns web UI, written in Svelte 5 with TypeScript and plain CSS.
[ADR 0001](../docs/adr/0001-svelte-for-the-web-ui.md) says why.

- `svelte/`: the UI. It works with example data from `src/api/` and is not connected to the server yet, except for the
  API reference.
- `chakra/`: the same dashboard in React and Chakra UI, built for the comparison and not developed further.

Run these from `ui/svelte/`:

```sh
npm ci
npm run dev     # Serve it for development.
npm run check   # Check the types.
npm run build   # Build it into dist/.
npm test        # Test the components and pages in Chromium and WebKit.
```

`src/ui/` has the shared components with the colours and sizes of the design, and `src/dns/` those that know
about clients and queries. [The plan](../docs/agent-plans/2026-12-31-001-ui-components.md) says what each is
for. `src/shell/` is around every page, and `src/pages/` has one folder for each page. `src/routes.ts` gives each page
its address. A state that the example data does not reach by itself is opened with `?state=`, for example
`/blocklists?state=empty` or `/query-log?state=failed`. `?as=viewer`, `editor` or `admin` opens a page with that role.
The first-run setup is at `/setup`, where every code of eight letters and digits works, except `K7QD-M2XP`. The
passwords that are typed there are only checked, and not kept.

The **API reference** at `/api-reference` shows the server's description of its API and can send requests. It reads
`/api/v1/openapi.json`. Without a server, `serveApiDescription.ts` answers it from `app/api/openapi.gen.json`, and every
other path under `/api/` with 404. [How to change the description](../docs/dev-doc/API_DESCRIPTION.md) also says
what the page can show. It is the only page that is loaded when it is opened, in a file of its own.

The **gallery** shows every component with its states. `npm run dev` serves it at
<http://127.0.0.1:5301/gallery/>. It is not part of the build.

The tests in `tests/` run against the gallery and the pages, on port 5310. Their browsers are installed once with
`npx playwright install chromium webkit firefox`. `npm run test:firefox` runs them in Firefox.

- The tests do not start while something else uses the port. `TEST_PORT=5320 npm test` takes another, and can run at
  the same time.
- On a Mac without `~/Library/Application Support/Firefox`, Firefox does not start in the tests. Create the
  folder, or set `CFFIXED_USER_HOME` to a folder that has it.
