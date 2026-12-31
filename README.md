<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/tlog-on-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/brand/tlog-on-light.svg">
    <img src="docs/brand/tlog-on-light.png" width="240" alt="TLOG">
  </picture>
</h1>

**Spend fewer tokens on repetitive logs.**

TLOG compresses logs into readable text for AI agents. The local CLI and Go library keep events in order, let agents verify original lines and send only new events as logs grow.

<!-- measurements -->
On **10.47 GB of public logs**, TLOG cut input tokens by **48.47%**. At an illustrative USD 2 per million input tokens, that takes the estimated bill from **\$6,757.44** to **\$3,482.19** for a saving of **\$3,275.25**.

## Input cost by log volume

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="benchmarks/charts/cost-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="benchmarks/charts/cost-light.svg">
  <img src="benchmarks/charts/cost-light.svg" width="1040" alt="Estimated savings by log volume for Elasticsearch, Sock Shop and Android">
</picture>

The chart compares the first 600 MB of each collection. The full benchmark above counts all 5,853 chunks with `o200k_base`. Elasticsearch accounts for most of the savings. 23 chunks grew. [Cost assumptions and exact counts](benchmarks/guides/scale.md#estimate-input-costs)

## Processing speed

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="benchmarks/charts/speed-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="benchmarks/charts/speed-light.svg">
  <img src="benchmarks/charts/speed-light.svg" width="1040" alt="14,001,234 Elasticsearch lines in 38.54 seconds at 211.9 MiB/s median">
</picture>

Timing includes gzip decompression, TLOG processing and hashing. Token counting and model calls are excluded. [Test setup](benchmarks/guides/scale.md#how-to-read-the-numbers) · [Incremental updates](benchmarks/guides/field.md)
<!-- /measurements -->

## Quickstart

[CLI guide](docs/cli.md) · [Go integration](docs/logging.md) · [Examples](examples/README.md) · [Benchmarks](benchmarks/README.md)

Use a large local file in place of `service.log`. Build from the repository root with Go 1.26+ or skip the build if you have a [portable ZIP](docs/portable.md).

```sh
go build -o tlog.exe ./cmd/tlog
./tlog.exe service.log -o service.view
./tlog.exe show service.log --lines 1000000-1000010
```

The first TLOG command writes a compact view to a new file. Give the agent [complete blocks with their definitions](docs/cli.md#keep-context-across-agent-calls) so it can interpret each row. The second retrieves eleven original lines around the millionth record. Replace that range with the one you need.

The first build may download dependencies. TLOG runs offline. Keep the original log for verification. The view can change formatting and does not redact secrets.

[Try a bundled example](docs/cli.md#quick-example) · [Reproduce the large-log benchmark](benchmarks/guides/scale.md#reproduce-from-source)

## Where TLOG fits

| If you want to… | Start here |
|---|---|
| Estimate savings on your own log | Use `stats` on a sample up to 1 MiB. [Compare strategies](docs/cli.md#measure-token-cost). |
| Follow a growing file | Repeat `./tlog.exe service.log --session incident --new`. After the first read, only newly completed lines appear. [Handle rotation and restarts](docs/cli.md#read-only-new-events). |
| Log directly from Go | Create `h := tlog.NewHandler(w)`, use `slog.New(h)` and check `h.Close()` at shutdown. [See the example and logging costs](docs/logging.md). |
| Keep an exact copy | [Pack and verify an archive](docs/cli.md#archive-the-original-bytes) for byte-for-byte recovery. |

## Explore further

- [16 debugging examples](examples/README.md) cover CI failures, mixed JSON, mobile logs and stack traces.
- [Format and guarantees](docs/spec.md) explains how to interpret a view and verify source lines.
- [Research notes](docs/research.md) and [diagnostic tasks](benchmarks/evaluation/README.md) describe what remains to be tested.

**Development preview.** Local testing covers Windows x64. See the [roadmap](ROADMAP.md) and [changes](CHANGELOG.md).

[Contributing](CONTRIBUTING.md) · [Agent instructions](AGENTS.md) · [Security](SECURITY.md) · [MIT license](LICENSE) · [Third-party notices](THIRD_PARTY.md)
