# Binary size of Cobra, YAML, mapstructure and Prometheus metrics

- Date: 2026-12-29
- Related: [RFC 0002](../rfc/0002-product-requirements.md),
  [RFC 0004](../rfc/0004-configuration.md),
  [RFC review decisions](../agent-plans/2026-12-26-001-rfc-review-decisions.md),
  [DNS library and storage](2026-12-26-001-dns-library-and-storage.md)

## Question

How much does Cobra add to the binary? What would a YAML library add for reading `config.yaml`, and is
mapstructure needed on top of it?

What does exposing Prometheus metrics cost with the official client library? Are there smaller
libraries, or is it better to write our own?

## Conclusions

The program grew between the two sets of measurements, so each has its own baseline. See
[Method](#method).

Cobra and config files, against the program with only `lookup`:

- Cobra adds 0.51 MB, about 8% of that binary.
- A maintained YAML library adds 0.20 to 0.72 MB and one module.
- mapstructure adds another 0.10 to 0.13 MB. It is not needed to read a config file: every YAML
  library tested decodes straight into Go structs.
- JSON from the standard library adds almost nothing, because the program already links it. It has no
  comments, which is awkward in a file edited by hand.
- Leaving out debug information saves more than any library choice in this group: 3.3 MB on
  darwin/arm64.

Metrics, against the program with `serve`:

- The official library, `prometheus/client_golang`, adds 2.23 MB, about 27%, and eight modules. With
  its default registry, which also reports on the Go runtime and the process, it adds 2.29 MB. Leaving
  out its HTTP handler brings it down to 1.91 MB.
- Smaller libraries exist. `VictoriaMetrics/metrics` adds 87 KB and three modules, and
  `bsm/openmetrics` adds 205 KB and one module.
- A hand-written package adds 71 KB and no modules, for 225 lines of code without comments and blank
  lines, plus its tests.
- Speed does not decide it. Apart from OpenTelemetry, every option records a value in under 0.2
  microseconds on the test machine.

Recommendation (a judgement, not a decision): write our own small package, because the few metric
types needed are simple and it adds no dependency. If maintaining it is unwelcome, use
`VictoriaMetrics/metrics` rather than the official library.

## Method

Both sets use the same tools and flags:

- Go 1.27.5, `CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`, as in the earlier measurements
- MB means 10^6 bytes, and KB means 10^3 bytes

linux/arm64 files grow in steps of about 64 KB, so small differences in file size mislead. The "Adds"
column is the sum of the non-empty sections of the linux/arm64 binary, which has no such steps.

| Baseline | Program | Modules | linux/arm64 | Sections |
| --- | --- | --- | --- | --- |
| A, for Cobra and config files | `lookup` with `--dot` | 6 | 6.62 MB | 6.57 MB |
| B, for metrics | A, and `serve` with HTTP and HTTPS | 6 | 8.19 MB | 8.13 MB |

B is 1.56 MB larger than A, probably mostly because it links `net/http`. The Cobra and config figures
were not measured again. They may be a little lower against B, which already links more of what those
libraries need.

### Cobra and config files

Each variant was built from a copy of the program at the time (baseline A). The config
variants load a small file with nested settings, a list of upstreams, durations and booleans, and use
the result.

The variant without Cobra has the same command built on the standard `flag` package.

### Metrics

Each variant was built from a copy of the working tree with `serve` (baseline B). It adds
`GET /metrics` to the existing HTTP server, and every request to `/healthz` updates:

- a counter of queries, labelled by type and result
- a gauge
- a latency histogram with ten buckets and `+Inf`

Runtime metrics are separate variants. "Adds" is measured against the same calls to an empty metrics
package, which itself adds 4 KB to B.

Each variant was run, and its output read by a separate program with the parser that Prometheus itself
uses (`prometheus/prometheus` v0.317.0). It checked the counts, that a label value with a quote, a
backslash and a newline came back unchanged, and that `+Inf` equals `_count`. Output in the text
format was also checked with `expfmt` and `promlint`.

The benchmarks ran on an Apple M4 Pro, in 10 runs of 0.1 s each. The machine was busy with other work,
so small differences mean nothing. The parallel figures use four threads that all update the same
series, which is the worst case.

## Measured

### Cobra (baseline A)

| Build | Modules | linux/arm64 | darwin/arm64 | Adds |
| --- | --- | --- | --- | --- |
| Program with the standard `flag` package | 4 | 6.16 MB | 6.30 MB | |
| Program with Cobra v1.10.2 | 6 | 6.62 MB | 6.81 MB | 510 KB |
| Empty program | 0 | 1.57 MB | 1.57 MB | |
| Empty program with Cobra | 2 | 2.42 MB | 2.52 MB | 947 KB |

- Cobra costs less in the real program because that already links packages Cobra needs, such as
  `reflect`.
- The Cobra build also has shell completion, which the `flag` build does not.
- Calling Cobra's `SetUsageTemplate` added 2.24 MB more, because the linker could then no longer remove
  unused methods. The program does not call it.

### Config file libraries (baseline A)

Differences are against the same program reading `key = value` lines with hand-written code. That code
and the config struct add 10 KB to the program with Cobra.

| Library | Modules | linux/arm64 | darwin/arm64 | Adds |
| --- | --- | --- | --- | --- |
| Hand-written `key = value` | 6 | 6.68 MB | 6.84 MB | |
| `encoding/json` | 6 | 6.68 MB | 6.84 MB | 0 KB |
| `github.com/BurntSushi/toml` v1.6.0 | 7 | 6.82 MB | 6.98 MB | 147 KB |
| `gopkg.in/yaml.v3` v3.0.1 | 7 | 6.82 MB | 7.05 MB | 201 KB |
| `go.yaml.in/yaml/v3` v3.0.6 | 7 | 6.82 MB | 7.05 MB | 202 KB |
| `go.yaml.in/yaml/v4` v4.0.0 | 7 | 7.08 MB | 7.31 MB | 467 KB |
| `github.com/goccy/go-yaml` v1.19.2 | 7 | 7.41 MB | 7.57 MB | 717 KB |

### mapstructure on top of YAML (baseline A)

| Combination | Modules | linux/arm64 | Adds to the same YAML library |
| --- | --- | --- | --- |
| `yaml/v3` and `go-viper/mapstructure/v2` v2.6.0 | 8 | 6.95 MB | 129 KB |
| `yaml/v4` and `go-viper/mapstructure/v2` v2.6.0 | 8 | 7.21 MB | 104 KB |
| `goccy/go-yaml` and `go-viper/mapstructure/v2` v2.6.0 | 8 | 7.47 MB | 105 KB |
| `yaml/v4` and `mitchellh/mapstructure` v1.5.0 | 8 | 7.21 MB | 79 KB |

### Build flags (baseline A)

On darwin/arm64, the program with Cobra is 10.14 MB from a plain `go build`, and 6.81 MB with
`-trimpath -ldflags='-s -w'`.

### Metrics (baseline B)

| Variant | Modules | linux/arm64 | darwin/arm64 | Adds |
| --- | --- | --- | --- | --- |
| Empty metrics package | 6 | 8.19 MB | 8.43 MB | |
| Standard library `expvar`, not Prometheus format | 6 | 8.26 MB | 8.46 MB | 32 KB |
| Hand-written | 6 | 8.26 MB | 8.51 MB | 71 KB |
| `VictoriaMetrics/metrics` v1.45.1 | 9 | 8.32 MB | 8.51 MB | 87 KB |
| `bsm/openmetrics` v0.5.0 | 7 | 8.39 MB | 8.65 MB | 205 KB |
| `prometheus/client_golang` v1.25.0, without `promhttp` | 14 | 10.16 MB | 10.31 MB | 1,905 KB |
| `prometheus/client_golang` v1.25.0, new registry | 14 | 10.49 MB | 10.67 MB | 2,234 KB |
| OpenTelemetry v1.48.0, Prometheus exporter v0.70.0 | 27 | 11.80 MB | 12.23 MB | 3,569 KB |

With metrics of the Go runtime. The number of series shows how much each reports on darwin/arm64,
beyond the 16 to 19 series of the program's own metrics:

| Variant | Runtime series | linux/arm64 | darwin/arm64 | Adds |
| --- | --- | --- | --- | --- |
| Hand-written | 6 | 8.32 MB | 8.53 MB | 84 KB |
| `VictoriaMetrics/metrics` | 108 | 8.39 MB | 8.55 MB | 173 KB |
| `bsm/openmetrics` | 17 | 8.52 MB | 8.70 MB | 259 KB |
| `prometheus/client_golang`, default registry | 45 | 10.49 MB | 10.72 MB | 2,287 KB |

- Of the official library's cost, the symbols of the protobuf packages alone account for 0.64 MB in a
  darwin/arm64 build with debug information. Their share of the runtime's tables comes on top. The
  text format does not use protobuf, but the library keeps its metrics in protobuf types.
- A new registry leaves the Go and process collectors out of the output, but not out of the binary: the
  package registers them with its default registry when the program starts.
- No build tag removes protobuf or the collectors. The zstd compression is already a separate package,
  which is not linked unless imported.
- No variant stops the linker from removing unused methods.
- `bsm/openmetrics` can compress its output with gzip, which accounts for about 50 KB.

What the output looked like:

- The hand-written variant and the official library wrote the same number of bytes for the same
  metrics, and `promlint` found nothing to report in either.
- `VictoriaMetrics/metrics` leaves the `HELP` text empty, and writes `TYPE` only after a call to
  `ExposeMetadata`. Its default `Histogram` type uses its own `vmrange` buckets. The variant used
  `PrometheusHistogram`, which has the usual `le` buckets.
- `bsm/openmetrics` always answers in the OpenMetrics format, whatever the client accepts. The
  Prometheus parser read it, but tools that know only the older text format may not.
- The Prometheus parser refuses the JSON of `expvar`. Its handler also shows the command line of the
  process.

### Recording a value

Median time for one operation, in nanoseconds:

| Variant | Counter | Counter, 4 threads | Counter, series kept | Histogram | Histogram, 4 threads |
| --- | --- | --- | --- | --- | --- |
| Hand-written | 18 | 27 | 1.8 | 4.8 | 114 |
| `expvar` | 25 | 36 | | 4.9 | 82 |
| `prometheus/client_golang` | 31 | 60 | 1.8 | 6.3 | 124 |
| `bsm/openmetrics` | 46 | 152 | 5.2 | 8.5 | 112 |
| `VictoriaMetrics/metrics` | 136 | 77 | 1.8 | 5.1 | 116 |
| OpenTelemetry | 301 | 97 | | 44 | 78 |

- "Counter" finds the series by its label values every time. "Series kept" finds it once and then
  updates it directly.
- Finding the series allocates 16 B in `expvar`, 32 B in `bsm/openmetrics`, 96 B in
  `VictoriaMetrics/metrics`, which needs the full name formatted as a string, and 296 B in
  OpenTelemetry. The other two allocate nothing. No histogram allocates.

### The hand-written package

It has counters, gauges, histograms, counters with up to three labels, and values read at each scrape.
It writes `HELP` and `TYPE`, escapes text, and is safe for concurrent use: a test with eight
goroutines passed under the race detector. It takes 225 lines without comments and blank lines, and 24
more for six runtime metrics. It limits a metric to 1,000 series and counts the rest under `other`, so
that label values from the network cannot use up memory.

Compared with the official library it has no labels on gauges and histograms, summaries, native
histograms, exemplars, OpenMetrics or protobuf output, compression, process metrics, or helpers for
tests. It also has no users to find its mistakes.

## Maintenance status

Read from the repositories and the Go module proxy on 2026-12-29.

| Library | Status |
| --- | --- |
| [Cobra](https://github.com/spf13/cobra) | Active. v1.10.2 is from 2025-12-03 |
| [`go.yaml.in/yaml`](https://github.com/yaml/go-yaml) v4 | Active. v4.0.0 is from 2026-11-04 |
| [`go.yaml.in/yaml`](https://github.com/yaml/go-yaml) v3 | Security fixes only. v3.0.6 is from 2026-10-13 |
| [`goccy/go-yaml`](https://github.com/goccy/go-yaml) | Not archived, but slower. v1.19.2 is from 2026-01-08 |
| [`gopkg.in/yaml.v3`](https://github.com/go-yaml/yaml) | Unmaintained, archived in April 2025 |
| [`go-viper/mapstructure`](https://github.com/go-viper/mapstructure) | Active. v2.6.0 is from 2026-12-20 |
| [`mitchellh/mapstructure`](https://github.com/mitchellh/mapstructure) | Archived in July 2024 |
| [`prometheus/client_golang`](https://github.com/prometheus/client_golang) | Active, Apache-2.0. v1.25.0 is from 2026-10-08 |
| [`VictoriaMetrics/metrics`](https://github.com/VictoriaMetrics/metrics) | Active, MIT. v1.45.1 is from 2026-12-07 |
| [`bsm/openmetrics`](https://github.com/bsm/openmetrics) | Active, Apache-2.0, but little used: 10 stars. v0.5.0 is from 2026-12-15 |

Looked at but not measured: [`rcrowley/go-metrics`](https://github.com/rcrowley/go-metrics) is
archived, [`pascaldekloe/metrics`](https://github.com/pascaldekloe/metrics) has had no release since
March 2023, and [`goforj/metrics`](https://github.com/goforj/metrics) is at v0.3.0 with one star.

## Already planned

- The [review decisions](../agent-plans/2026-12-26-001-rfc-review-decisions.md) recommend Prometheus
  metrics for v1. No RFC mentions them yet, nor who may read them.
- RFC 0002 plans statistics for the UI and API, with a 24 MB budget shared with the recent query log.
  They are separate from metrics.

The [text format](https://prometheus.io/docs/instrumenting/exposition_formats/) is small and
documented. Prometheus 3 refuses a scrape without a valid `Content-Type`.

## Inferred

- mapstructure helps when settings from several sources are merged into a map first, or when the target
  type is only known after reading part of the data. Neither applies to reading one file.
- Cobra's `SetHelpTemplate` and `SetVersionTemplate` probably have the same cost as
  `SetUsageTemplate`, from reading its source.
- On the query path it is best to find each series once and keep it. The labels should come from fixed
  lists, such as known query types and results, never from names or addresses in a query.
- The parallel cost comes mostly from several cores updating the same memory. A Raspberry Pi will be
  slower than the test machine, but one counter and one histogram value per query should still be
  small next to the 1 ms target for a cached answer.
- Any of the options fits the target of 20 MB for the stripped binary in RFC 0002, but SQLite and the UI
  are still to come. The official library would take about a tenth of that target.
- Statistics and metrics could read the same counters, so that a query is not counted twice.

## Not verified

- The Linux binaries were built but not run. The darwin/arm64 ones were run, and all config libraries
  gave the same result. The same holds for the metrics variants, except that their output differs as
  described.
- Memory use.
- Speed on a Raspberry Pi or any other ARM board.
- A scrape by a running Prometheus server. Only its parser was used.
