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

`minidns serve` runs the server until it gets SIGINT or SIGTERM. For now it only answers `GET /healthz`. Pass
`--http-listener`, `--https-listener` or both. With `--dev` and neither of them, it serves HTTP on
`127.0.0.1:8778`. HTTPS uses a self-signed certificate that is generated at each start.
`--cluster-listener` is a placeholder and does nothing yet.

```sh
go run ./cmd/minidns serve --dev
go run ./cmd/minidns serve --http-listener 0.0.0.0:80 --https-listener 0.0.0.0:443
```
