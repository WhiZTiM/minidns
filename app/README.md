# app

The minidns server, written in Go. This directory is the root of the Go module.

Intended structure, created as it is needed:

- `cmd/minidns/`: the main package. Keep it thin: flags, config loading, wiring.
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
  addresses. Paths under `/api/` are for the API, which has no endpoints yet. All other paths are for the web
  UI, which is a placeholder.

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
