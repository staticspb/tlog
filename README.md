<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/tlog-on-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/brand/tlog-on-light.svg">
    <img src="docs/brand/tlog-on-light.png" width="240" alt="TLOG">
  </picture>
</h1>

**Give AI agents more log history for the same token budget.**

TLOG is a local CLI and Go library that turns logs into compact, readable text. It groups repeated messages and shared JSON fields, keeps events in order, and lets an agent go back to the original lines. When a file grows, the agent can pick up where it left off.

[Quickstart](#quickstart) · [CLI guide](docs/cli.md) · [Go integration](docs/logging.md) · [Examples](examples/README.md) · [Benchmarks](benchmarks/README.md)

<!-- measurements -->
## One Elasticsearch log, 14,001,234 lines

Reading every line of this 8.57 GB public log through TLOG saved **1,499,298,770 tokens (56.67%)**. We split the file at line boundaries into 4,088 independent chunks of up to 2 MiB and counted `o200k_base` tokens across all chunks.

| Public logs | Original tokens | TLOG tokens | Saved |
|---|---:|---:|---:|
| Elasticsearch | 2,645,640,764 | 1,146,341,994 | 56.67% |
| All three collections including Elasticsearch | 3,378,717,587 | 1,741,093,957 | 48.47% |

Across 1,043 files (10.47 GB), 23 of 5,853 chunks grew with the default byte-based selection. Elasticsearch drives most of the [gain over dev.4](benchmarks/guides/scale.md#what-changed-since-dev4). These counts measure token cost only. No model was called.

<details>
<summary>Compare Elasticsearch, Android and Sock Shop</summary>

![Token savings by log collection](benchmarks/charts/volume.svg)

A [separate four-poll test](benchmarks/guides/field.md) saved **24.37%** over plain text with the same cursor on 78 short samples.

See [datasets and methodology](benchmarks/guides/scale.md) or open the [interactive report](benchmarks/index.html) locally after extraction.

</details>
<!-- /measurements -->

## Quickstart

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
