<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/tlog-on-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/brand/tlog-on-light.svg">
    <img src="docs/brand/tlog-on-light.png" width="240" alt="TLOG">
  </picture>
</h1>

**Cut log token costs. Keep the sequence of events.**

TLOG is a local CLI and Go library for AI agents investigating incidents. It shares repeated text and JSON keys across events while preserving source order. An agent can verify any line with `show` and pick up new entries with `--session incident --new`.

**Did the failed request recover, or did a different request succeed?** In the [retry example](examples/quickstart/retry.log), the first `200` belongs to B. Request A returns `504` twice before succeeding on line 5.

<!-- measurements -->
On **10.47 GB of public logs**, TLOG used **48.47% fewer input tokens** overall with `o200k_base`. At an illustrative USD 2 per million input tokens, that takes the estimated bill from **\$6,757.44** to **\$3,482.19** for a saving of **\$3,275.25**.

## Input cost by log volume

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="benchmarks/charts/cost-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="benchmarks/charts/cost-light.svg">
  <img src="benchmarks/charts/cost-light.svg" width="1040" alt="Estimated savings by log volume for Elasticsearch, Sock Shop and Android">
</picture>

The chart covers the first 600 MB of each collection. Full-collection savings vary by workload (Elasticsearch 56.67%, Android 15.06%, Sock Shop 25.87%). The overall rate weights each collection by its original token count. Elasticsearch dominates the total. Of 5,853 chunks, 23 grew. [Counts and cost assumptions](benchmarks/guides/scale.md#estimate-input-costs)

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

The first build may download dependencies. TLOG runs offline. Keep the original log for verification. A view preserves file order, even when timestamps arrive out of order. It can change formatting and does not redact secrets.

[Try a bundled example](docs/cli.md#quick-example) · [Reproduce the large-log benchmark](benchmarks/guides/scale.md#reproduce-from-source)

## Where TLOG fits

Use TLOG when the agent needs to follow a request across retries or check what happened just before an error. A template count can be much smaller when you only need frequencies. For automatic command interception, use a CLI proxy. TLOG runs when you invoke it or wire it into your application.

[Compare an ordered view with a template summary](benchmarks/guides/cli.md#what-survives-compression) on the same 1,000 HTTP events.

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
