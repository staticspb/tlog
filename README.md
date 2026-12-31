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
On **10.47 GB of public logs**, TLOG cut input tokens by **48.47%**. At an illustrative USD 2 per million input tokens, that would save **$3,275.25** across the full benchmark.

![Estimated input cost falls from $6,757.44 to $3,482.19](benchmarks/charts/cost.svg)

**Estimate your savings** with the [offline calculator](benchmarks/index.html) after downloading it. The benchmark counted 3,378,717,587 original and 1,741,093,957 compressed `o200k_base` tokens. Elasticsearch dominates the mix. Of 5,853 chunks, 23 grew. The estimate assumes all text is billed once at the same uncached rate. It excludes processing, follow-up calls and output tokens.

## Processing speed

**14,001,234 lines in 38.54 seconds** (211.9 MiB/s). The Go library processed one 8.57 GB Elasticsearch file locally. Median of three runs including gzip decompression and hashing, without token counting or model calls.

[Compare log types](benchmarks/guides/scale.md) · [See the test setup](benchmarks/guides/scale.md#how-to-read-the-numbers) · [Measure incremental updates](benchmarks/guides/field.md)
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
