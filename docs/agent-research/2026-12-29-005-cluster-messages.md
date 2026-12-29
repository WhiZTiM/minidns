# Messages between cluster nodes: encoding, transport and envelope

- Date: 2026-12-29
- Related: [RFC 0005](../rfc/0005-clustering-design.md), [RFC 0006](../rfc/0006-clustering-data.md),
  [RFC 0014](../rfc/0014-development-and-testing.md),
  [RFC 0015](../rfc/0015-cluster-simulation-harness.md),
  [Binary size of dependencies](2026-12-29-002-dependency-binary-size.md)

## Question

How should nodes exchange messages: JSON or Protocol Buffers, over gRPC, WebSocket, plain HTTP requests or
our own frames? Ease of development and debugging count most, then binary size, then reliability. Traffic
is low, so speed counts last.

## Conclusions

Recommendation (a judgement, not a decision):

- **Encoding: JSON**, with `encoding/json`. This agrees with RFC 0014.
- **Transport: plain HTTP/1.1 requests both ways** over TLS 1.3 on port 6813, with `net/http`. Every node is
  a client and a server. This departs from RFC 0005, which proposes frames on one long-lived connection.
- **Envelope:** one small JSON object with the payload as `json.RawMessage`. The sender is taken from the TLS
  certificate, not from the envelope.
- Keep the transport behind a small interface, which the simulator needs anyway. The choice can then be
  changed later.

Why:

- Plain HTTP took 222 lines by hand, against 432 for JSON frames. The difference is matching replies to
  requests, settling duplicate connections, and ordering writes. HTTP needs none of it.
- A message can be sent with `curl`. A blocklist is a `GET` with `Range`, and passing on an API request is
  `httputil.ReverseProxy`, with no limit on the size of the answer.
- It adds 123 KB and no module, once the program has an HTTP client. List downloads need one, which costs
  475 KB by itself.
- Protocol Buffers add 1.5 MB, and gRPC 3.0 to 5.9 MB, to a binary of 8.5 MB.

The strongest argument against it: if A can connect to B but B cannot connect to A, frames carry
everything on A's connection. With plain HTTP, heartbeats still pass both ways, because the answer to one
carries the other, but B cannot send A an API request. In a cluster of two there is no third node to pass it
through. If one-way links must be fully supported, choose JSON frames as in RFC 0005.

## Method

Eight prototypes with the same behaviour: three nodes in a mesh on loopback, TLS 1.3 with certificates on
both sides, heartbeats, a message passed on and handled once, a request with a reply, and a transfer.

- `frames`, `WebSocket` and `HTTP/2 stream` share one package that manages links. Only dialling, accepting and
  delimiting messages differ.
- `HTTP/1.1` and `HTTP/2` are one program with a setting. gRPC and Connect use ordinary calls both ways, and a
  server stream for the transfer.
- All pass the same tests under the race detector: basic exchange, restart of a node, a link that can be
  opened from one side only, a wrong cluster key, and rubbish sent by a member. Each ran with the proof of RFC
  0005 and with a derived CA (see [below](#authentication)).

Go 1.27.5 on an Apple M4 Pro that was busy with other work. Small differences in time mean nothing. Sizes are
stripped linux/arm64 builds of a copy of the working tree, with `CGO_ENABLED=0`, measured as the sum of
sections as in the [earlier entry](2026-12-29-002-dependency-binary-size.md). KB means 10^3 bytes.

Versions: grpc v1.86.0, protobuf v1.36.12, connect v1.21.1, coder/websocket v1.8.17, gorilla/websocket v1.5.3,
fxamacker/cbor v2.10.0, tinylib/msgp v1.6.5, protobuf-go-lite v0.20.0.

## Measured

### Transports

| Variant | Adds | Modules added | Lines by hand | Generated | Memory, 7 idle peers | Heartbeat during a transfer, 1 MiB/s | Silent connection loss |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Frames, JSON | 76 KB | 0 | 432 | 0 | 11.9 MB | 35 ms, worst 71 | Recovers |
| Frames, protobuf | 1,528 KB | 1 | 501, and `.proto` | 693 | 13.5 MB | 36 ms, worst 72 | Recovers |
| WebSocket, JSON | 336 KB | 1 | 455 | 0 | 13.5 MB | 36 ms, worst 70 | Recovers |
| HTTP/2 stream, JSON | 97 KB | 0 | 468 | 0 | 12.2 MB | 36 ms, worst 72 | Recovers |
| **HTTP/1.1 requests, JSON** | 123 KB | 0 | 222 | 0 | 14.4 MB | 3 ms, worst 6 | Recovers |
| HTTP/2 requests, JSON | 123 KB | 0 | 222 | 0 | 14.4 MB | 4 ms, worst 70 | Only with pings turned on |
| gRPC, protobuf | 3,040 KB | 4 | 241, and `.proto` | 891 | 14.6 MB | 3 ms, worst 99 | After 10 s |
| Connect, protobuf | 2,315 KB | 2 | 179, and `.proto` | about 840 | 33.2 MB | 4 ms, worst 12 | Only with pings turned on |

- **Adds** is against the program with an HTTP client (8.92 MB of sections). Without that client, JSON frames
  still add 76 KB, and HTTP requests add 598 KB.
- gRPC is built with the tag `grpcnotrace`. Without it, gRPC adds 5,893 KB: it then links `html/template`, and
  the linker can no longer remove unused methods.
- `gorilla/websocket` adds 208 KB. Only its size was measured.
- **Lines** leave out comments, blank lines and what all variants share: 91 lines of types and 242 of
  authentication. The `.proto` file is 51 lines. It needs `protoc` and one or two plugins.
- **Memory** is `RssAnon` of one node of eight on Linux in a container, median of three. A process that
  runs no node uses 4.5 MB. The high figure for Connect was not explained.
- **Heartbeat** is the median and worst age on arrival, over five transfers of 4 MiB through a proxy limited to
  1 MiB/s. The proxy shares the link fairly between connections, which favours variants that use more than one.
  Without a limit the worst was under 3 ms everywhere. All are far below the failure timeout of 8 s.
- **Silent connection loss** makes every open connection swallow data without closing. Except for
  gRPC, variants recovered in about a second, as their timeouts were set. That HTTP/2 needs pings was seen with plain
  requests. Connect uses the same client, and was only run with pings.
- Memory and timings were measured with Ed25519 node keys, and sizes, `curl` and the final test run with P-256.

### Encodings

| Encoding | Adds alone | Modules | Heartbeat, 7 peers | Encode, decode | 2,500 packets | Encode, decode | The same, gzip |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `encoding/json` | 8 KB | 0 | 371 B | 1.6, 2.3 µs | 882 KB | 1.4, 2.5 ms | 36 KB |
| `encoding/json/v2` | not measured | 0 | 371 B | 1.6, 2.0 µs | 882 KB | 1.5, 2.2 ms | 37 KB |
| protobuf | 1,480 KB | 1 | 216 B | 1.1, 1.2 µs | 695 KB | 0.9, 1.0 ms | 38 KB |
| `protobuf-go-lite` | 180 KB | 2 | 216 B | 0.3, 0.5 µs | 695 KB | 0.3, 0.6 ms | 38 KB |
| CBOR | 364 KB | 2 | 269 B | 0.6, 1.4 µs | 790 KB | 0.5, 1.2 ms | 39 KB |
| MessagePack, `msgp` | 129 KB | 2 | 263 B | 0.3, 0.4 µs | 788 KB | 0.3, 0.4 ms | 39 KB |

Median of 10 runs. The heartbeat is inside its envelope. After gzip, JSON is the smallest for a sync. gob was
not measured: it is only for Go, and unsuited to messages that stand alone.

Since Go 1.27, [`encoding/json/v2`](https://go.dev/doc/go1.27) is in the standard library, and `encoding/json`
is built on it, so the program already links both.

### Stored values do not always survive JSON

RFC 0006 stores values as JSON and hashes them. `json.RawMessage` does **not** keep its bytes:

| Stored | After `encoding/json` | After `encoding/json/v2` |
| --- | --- | --- |
| `{"a": 1}` | `{"a":1}` | `{"a":1}` |
| `"x<y"` | `"x\u003cy"` | unchanged |
| `"\u00e9"` | unchanged | `"é"` |
| the same key twice | unchanged | refused |

Two nodes would then hold one version with different digests and sync for ever. The remedy is one rule: **pass a
value through `json.Marshal(json.RawMessage(v))` once, when it is written, and store and hash the result.** More
trips then change nothing, also when nested. A fuzz test found no exception in 4.4 million runs. Moving to
v2 needs `jsontext.PreserveRawStrings(true)`.

Protocol Buffers keep a `bytes` field exactly, but a hash must never cover the encoded message, because
[the encoding is not canonical](https://protobuf.dev/programming-guides/serialization-not-canonical/).

### Untrusted input

- `encoding/json` refused a million open brackets with an error. A short fuzz run of the envelope found no
  panic. Size is bounded with `http.MaxBytesReader`.
- v1 accepts a repeated field, taking the last, and accepts `FROM` for `from`. v2 refuses the first and ignores
  the second, so it is the stricter choice for envelopes.
- The certificate is checked before any HTTP is parsed, so a stranger never reaches the HTTP code.

### Versions

- An old node ignores fields and types it does not know, in JSON and in protobuf.
- When an old node **passes on** a message, unknown types and their bodies survive in both. An unknown field of
  the envelope itself is lost in JSON and kept in protobuf. New data therefore belongs in the body.

### Debugging

| | What a developer types | In a log or decrypted capture |
| --- | --- | --- |
| HTTP, JSON | `curl -k --cert b.crt --key b.key https://192.0.2.10:6813/cluster/v1/messages -d '{"v":1,"id":"t1","from":"b","type":"ask","body":{"q":"hello"}}'` | The same text, with a status code |
| Frames, JSON | A script that writes the length and type, piped into `openssl s_client` | Text after five bytes of header |
| WebSocket | A separate tool such as `websocat` | Text, but masked from client to server |
| gRPC | `grpcurl`, with the `.proto` file | Binary |
| Connect | `curl` with JSON, on a path for each method | Binary between nodes |

- curl, `openssl` and `grpcurl` were run against the prototypes. The WebSocket row was not.
- A capture needs the TLS secrets, through
  [`KeyLogWriter`](https://pkg.go.dev/crypto/tls#Config), in every variant.
- The curl that ships with macOS cannot load an Ed25519 certificate. Node keys on P-256 work.
- With the proof of RFC 0005, none of these tools can connect.

## Authentication

The exporter proof works with every transport, if it is exchanged on the TLS connection before the
protocol starts. The same wrapper served all eight variants. gRPC needs it as custom credentials. Putting the
proof in a first HTTP request is a bad fit, because a client may open a new connection at any moment.

A simpler option was also tested: every node **derives the same CA key from the cluster key** with HKDF, and signs
its own certificate. Ordinary TLS verification then proves knowledge of the cluster key in both directions,
and the member list still pins node IDs.

- It removes the proof messages, and lets `curl` and `openssl` connect with a node's certificate.
- The acceptor proves itself first, which answers open question 7 of RFC 0005. Accepting two CAs for a while
  would answer question 5, on changing the key.
- RFC 0005 rejected a CA because every node would hold its key. Every node already holds the cluster key, which
  is worth as much.
- A stolen certificate and private key would be enough to connect, without the cluster key. This needs a security
  review before it is chosen.

## Found only by writing the code

- **Go's HTTP/2 client keeps using a dead connection.** Each request timed out, and the next went to the same
  connection. It had not recovered after 60 s. Setting
  [`SendPingTimeout`](https://pkg.go.dev/net/http#HTTP2Config) fixed it. HTTP/1.1 drops a connection whose
  request timed out.
- **gRPC does not ping more often than every 10 s**
  ([keepalive](https://pkg.go.dev/google.golang.org/grpc/keepalive)), which is longer than the failure timeout of
  RFC 0005. Its calls also fail at once while a dial backs off, unless `WaitForReady` is set.
- **WebSocket and an HTTP/2 stream save almost nothing.** They replace about 40 lines of framing. Replies,
  duplicate connections, write order and slow peers remain ours to handle.
- **Frames need a pull for each chunk.** If the sender pushes a file, a slow reader holds up everything on the
  connection. RFC 0006 already describes asking for one chunk at a time.
- A `POST` is only sent again by itself after a stale connection if it has an `Idempotency-Key` header
  ([`Transport`](https://pkg.go.dev/net/http#Transport)). The message ID serves.

## Proposed changes

No RFC was changed. If the recommendation is accepted:

- An ADR for JSON over HTTP/1.1 requests.
- RFC 0005: replace frames, `ready`, `drop`, `close` and the rule for duplicate connections with requests.
  `state` becomes the first request to a peer. A heartbeat is answered with a heartbeat. State what a one-way link
  still allows.
- RFC 0005: drop the size limit on relayed requests that comes from the frame. Decide between proof and derived CA.
- RFC 0006: add the rule for writing values. Fetch lists with `GET` and `Range`, on their own connection.
- RFC 0014 and 0015: the interface between nodes is "send a message, get a reply or an error", not dial and listen.

## Inferred

- Frames remain a good second choice: the smallest, one connection for each pair, and full use of a one-way link.
- Heartbeats need no table of message IDs. As RFC 0005 says, incarnation, boot counter and sequence number are
  enough. The message ID is for logs and for retries.
- Browsers and proxies do not matter here. Nodes talk directly, and a proxy that ends TLS breaks certificates on both
  sides in every variant. Behind NAT, plain HTTP needs a forwarded port on each node, and frames on one of two.
- Eight nodes that pass heartbeats on cause about 200 requests a second in the whole cluster, or 25 for each node.

## Not verified

- Raspberry Pi or any other small board, real Wi-Fi, and real NAT.
- CPU use of eight nodes that pass heartbeats on. The prototypes sent heartbeats to direct peers only.
- The state machines, sync and merging. The simulator idea was tried on two nodes only: requests went straight to
  the other node's handler, with fake time from `testing/synctest`, a delay and a lost answer.
- A long soak, a full fuzzing campaign, and a security review of either way to authenticate.
