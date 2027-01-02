# app

The minidns server, written in Go. This directory is the root of the Go module.

Intended structure, created as it is needed:

- `cmd/minidns/`: the main package. Keep it thin: flags, config loading, wiring.
- `api/`: the HTTP API and its description. `api/models/` has its JSON types, without HTTP.
- `router/`: which handler answers each path, with the table of the API's routes.
- `internal/`: everything else, one package per concern.

Run Go commands from this directory:

```sh
go build ./...
go vet ./...
go test -race ./...
```

## Commands

`minidns lookup <name>` prints the CNAMEs and the IPv4 and IPv6 addresses of a hostname. It asks
either `1.1.1.1` or `8.8.8.8`, chosen at random. With `--dot`, the queries are encrypted with DNS over
TLS.

```sh
go run ./cmd/minidns lookup example.com
go run ./cmd/minidns lookup --dot example.com
```

`minidns serve` runs the server until it gets SIGINT or SIGTERM. Pass at least one listener:

- `--dns-listener` answers DNS queries over UDP and TCP by forwarding them to public resolvers. It refuses
  clients that are not on a local network, and clients that send more than 100 queries per second for long.
  There is no cache or blocking yet.
- `--http-listener` and `--https-listener` answer `GET /healthz`, and `GET /metrics` in the Prometheus text
  format. Anyone who can reach them can read the metrics, which contain no names from queries and no client
  addresses. Paths under `/api/` are for the API, which has only its own
  description yet, at `/api/v1/openapi.json`. All other paths are for the web
  UI, which is a placeholder.

The API answers only if the `Host` header is `localhost`, an address of the system, its host name, or that name with
`.local`. For another name or address, such as that of a reverse proxy or of a container's host, repeat
`--http-allowed-host` for each. Nobody can sign in yet, so everything but the description is refused. Only with `--dev`,
and only if every HTTP and HTTPS listener is on a loopback IP address, whoever reaches the API is root.

The log goes to standard error. If nobody reads it, entries are dropped and counted, and the server goes on.

In a container with a memory limit, the server keeps its own memory below 80% of it where it can. Set `GOMEMLIMIT`,
such as `GOMEMLIMIT=100MiB`, to choose another limit, or to have one outside a container.

With `--dev`, DNS defaults to `127.0.0.1:8753`, and HTTP to `127.0.0.1:8778` if neither HTTP flag is given.
On macOS, use `0.0.0.0` rather than `[::]` for DNS, or IPv4 clients get no replies over UDP.

With at least one `--cluster-peer name=host:port`, the node connects to the other nodes of a cluster and exchanges
heartbeats with them. Nothing is replicated yet, and no node becomes primary. Each node needs `--cluster-node-name`,
and three PEM files: `--cluster-cert-file`, `--cluster-cert-key-file` and `--cluster-ca-file`. The certificate must
have the node's name as its only DNS name. Use a CA that signs for this cluster only. The nodes connect to each other's
`--cluster-listener`, `0.0.0.0:8768` by default.

```sh
go run ./cmd/minidns serve --dev
go run ./cmd/minidns serve --http-listener 0.0.0.0:80 --https-listener 0.0.0.0:443
go run ./cmd/minidns serve --dns-listener 0.0.0.0:53
```

## API

[How to add an endpoint](../docs/dev-doc/API_ENDPOINTS.md).

`api/openapi/openapi.yaml` describes the HTTP API by hand. It is built into the server, which answers
`GET /api/v1/openapi.json` with it. [How to change it](../docs/dev-doc/API_DESCRIPTION.md).

## Databases

`internal/db` opens the two SQLite databases in the data directory. Nothing uses it yet, so `serve` creates no files.

- `cluster.db`: the configuration and the journal of its changes, which every node of a cluster holds. If it is damaged, opening it fails and the file is left as it is.
- `local.db`: what only this node knows, such as statistics. While minidns is stopped it can be deleted, together with
  `local.db-wal` and `local.db-shm` if they are there. If it is damaged, it is renamed to `local.db.damaged` and created
  again.

[`sql-schema.sql`](sql-schema.sql) describes every table. [ADR 0003](../docs/adr/0003-sqlite-for-storage.md) has the
reasons for this design.

To change the schema:

1. Add a file with the next number to `internal/db/migrations/cluster/` or `internal/db/migrations/local/`, such as
   `0002_add_client_notes.sql`. Never change a migration that has been released.
2. Make the same change in `sql-schema.sql`, with its explanation, and raise `PRAGMA user_version` at the end of that
   part to the number of the migration. The migration itself must not set it, nor begin or commit a transaction.
3. Run `go test ./internal/db`.

`TestMigrationsMatchDocumentedSchema` loads each part of `sql-schema.sql` into one database and the migrations into
another. It fails if tables, columns, types, constraints, indexes or the version differ. Comments and the order of
columns do not count.

Foreign keys are not enforced while a migration runs, so that it can build a table again. They are checked before it is
committed.
