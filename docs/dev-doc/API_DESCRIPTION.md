# The description of the API

The files in `app/api/openapi/` describe the HTTP API in OpenAPI 3.1. They are written by hand. `openapi.yaml` has what
every operation shares and lists every path, and each area has a file of its own, such as `blocking.yaml`.
[`CONVENTIONS.md`](../../app/api/openapi/CONVENTIONS.md) in that folder says how they are written. The server answers
`GET /api/v1/openapi.json` with the result, and the web UI shows it at `/api-docs`.

The description covers the whole of [RFC 0008](../rfc/0008-api-design.md), although the server has only one operation
so far. The others have `x-status: planned`.

```mermaid
flowchart LR
    yaml["openapi/*.yaml<br/>written by hand"] -- "make api" --> json["openapi.gen.json"]
    json -- "make api" --> packed["openapi.gen.json.gz"]
    packed -- "go:embed" --> server["GET /api/v1/openapi.json"]
    server --> page["/api-docs"]
    json -- "npm run dev, tests" --> page
```

## Change it

1. Run `npm ci --ignore-scripts` in `ui/svelte/` once. It installs Redocly CLI, which checks and bundles the file.
2. Edit the file of the area, or `openapi.yaml` for a new path or a shared part.
3. Run `make api` in the root of the repository, and commit the two generated files with the YAML. The server is built
   from them, so `go build` needs neither Node.js nor Redocly.
4. Run `npm test` in `ui/svelte/`. It fails if the description uses something that the page does not show.

`make api-check` changes nothing and fails if step 3 was forgotten. So does `go test ./api` in `app/`, if only the
packed file is old.

An operation that is described before the server has it has `x-status: planned`: the page says so and does not offer
to send it. Remove the mark when the route is added. A test in `app/router` fails if a route has no operation, if an
operation without the mark has no route, or if a route still has the mark.

A schema whose description has the word PROPOSED is a shape that no RFC fixes yet. The envelope and the errors are those
that RFC 0008 proposes, and may change with it.

## What the page shows

`keywords` in `ui/svelte/src/pages/api/description.ts` is the one list of what is supported. It stands beside the types
that the page uses, and TypeScript fails if the two differ. The tests read the description with the list, and the page
itself names what it leaves out, for a server that is newer than the list.

- **Schemas:** `type` with several types, `properties`, `required`, `additionalProperties`, `items`, `allOf`, `oneOf`
  with `discriminator`, `enum`, `const`, `default`, `examples`, `format`, `pattern`, the limits of numbers, texts and
  lists, and a schema that has itself inside.
- **Operations:** parameters in the path, the query and headers, JSON bodies, responses with their headers, written
  examples, and what signing in they need. Without a written example the page makes one from the schema.
- **Text:** paragraphs, lists with `-`, `code` and **bold**. HTML is shown as text.

Not supported are `anyOf`, `not`, more than one `oneOf` in an `allOf`, references to other files, cookies as parameters,
other media types than `application/json`, webhooks, callbacks and links. To use one, show it on the page first and add
it to `keywords`.

## Send a request from the page

"Try it" sends a real request to the server that the page came from, and to no other. The browser adds the session
cookie by itself. The page fills in `Idempotency-Key`, and asks before a `DELETE`.

There is no signing in yet. Once there is, a write also needs `X-CSRF-Token`, which `RequestConsole.svelte` does not
send.
