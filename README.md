# TLOG

Shrink repeated log lines for an AI agent while keeping the original evidence easy to find. Local Go library and CLI, currently a development preview.

[Examples](examples/README.md) · [Benchmark guide](benchmarks/README.md) · [Go integration](docs/logging.md) · [Format and guarantees](docs/spec.md) · [Portable setup](docs/portable.md)

| What you have | Where to start |
|---|---|
| Existing logs | Run `./tlog.exe stats FILE --json` on a sample up to 1 MiB. Check a rare event with `show`. |
| A Go application | Compare [direct logging and staged conversion](docs/logging.md) before choosing a handler. |
| A growing file | [Read only new events](#read-only-new-events) and keep the session generation. |
| A per-event JSON consumer | Keep JSON at the destination. Give an agent a separate view of retained logs. |

Eight identical heartbeats followed by a timeout and a successful retry become three lines. Try [the input](examples/quickstart/repeated.log).

```text
@t repeat L1-8 x8 INFO worker heartbeat queue=orders
ERROR req=A status=504
INFO req=A status=200
```

<!-- measurements -->
| Input | Original | View | Savings |
|---|---:|---:|---:|
| HTTP, 1,000 synthetic | 63,524 | 40,639 | 36.03% |
| AWS, 1,000 documents | 135,387 | 80,563 | 40.49% |
| CI, 12 prior holdout projects | 353,263 | 309,735 | 12.32% |
| All 50 inputs | 1,540,176 | 1,228,045 | 20.27% |

Whole-text `o200k_base` counts with token selection. 2 of 50 inputs grew. Median savings were 6.07%. The suite includes overlapping representations. See [results and limitations](benchmarks/guides/cli.md). No model accuracy measurements yet.

Across 78 [additional public samples](benchmarks/guides/field.md) from Elasticsearch, Sock Shop and Android, the default saved 25.51% of o200k_base tokens. With `--tokenizer o200k_base` the savings rose from 13.82% in dev.2 to 27.76% in dev.3. These samples are separate from the table above.

For 1,000 synthetic Go requests, the direct handler used **21,068 instead of 39,999 tokens** (47.33% saved with o200k_base). Direct and staged compression produced identical bytes. Median times were 263 ns/event for plain JSON, 373 for direct TLOG and 1,189 for JSON followed by TLOG. Flushing every event saved zero tokens. See the [Go comparison and reproduction guide](docs/logging.md) for conditions, verification and trade-offs.
<!-- /measurements -->

## Build and try

Already have a portable ZIP? Extract it and open START.md. [Portable instructions](docs/portable.md) include a Windows example that appends a record between polls.

Install Go 1.26 or newer. The first build downloads modules. Runtime works offline with no account or configuration.

```sh
go build -o tlog.exe ./cmd/tlog
./tlog.exe examples/quickstart/repeated.log
./tlog.exe stats examples/quickstart/events.jsonl --json
./tlog.exe show examples/quickstart/retry.log --lines 3-5
./tlog.exe pack examples/quickstart/retry.log -o sample.tlog
./tlog.exe verify sample.tlog
./tlog.exe unpack sample.tlog -o restored.log
```

Use `.\tlog.exe` in CMD. Bash and PowerShell accept `./tlog.exe`. On Unix choose any executable name. Omit the input for a pipe. Use `go test ./... 2>&1 | ./tlog.exe` for text. Preserve the upstream status separately, for example with Bash `set -o pipefail`. Shells may transform bytes before delivery. Use file paths to verify exact restoration.

The view preserves occurrence order. It groups adjacent repeats and homogeneous JSON objects. Mixed formats can share a local dictionary. Other lines stay literal with escaping for unsafe text. `--strategy raw|runs|rows|ansi|dict|basic|auto` controls grouping. Default selection compares byte lengths. Add `--tokenizer o200k_base` or `--tokenizer cl100k_base` to reject block candidates that do not save tokens. Stats uses the token selector, defaulting to o200k_base, and counts the whole input and view up to 1 MiB each. See [the format](docs/spec.md) for limits. The view is not an archive. No redaction or lossy summaries are applied.

Data uses stdout. Errors use stderr. Exit 0 means success, 1 operational failure, 2 usage error, 3 invalid archive and 4 a resource limit. Output paths must be new. Review the [implementation brief](docs/build-prompt.md) for plans. TLOG remains a provisional name.

A `@t dict` block defines aliases such as `~a` once and keeps one body line per source line. Use `--strategy dict` to isolate the dictionary, or `--strategy basic` to skip its CPU and memory overhead while keeping the previous automatic strategies. Default mode tries a dictionary on ungrouped safe text. Exact mode also tries it on mixed groups. See [the paired comparison](benchmarks/guides/field.md) for results and costs.

For colorized CI output, automatic mode can replace repeated terminal commands with printable aliases. Each `@t ansi` block defines its own mapping. Literal tildes are doubled. Use `--strategy ansi` to compare this candidate with safe text alone. The archive still stores every original byte.

The counter treats log text as ordinary input. The CLI includes a compatibility fix for whitespace spanning multiple line breaks, including indented blank lines in CRLF files. Counts exclude model-specific chat wrappers and subsequent requests.

## Try different formats

The [inspection lab](examples/README.md) has 16 offline examples with questions, expected signals and source line numbers. Start with `./tlog.exe examples/lab/services.log` and check the failed worker with `./tlog.exe show examples/lab/services.log --lines 8`. Try the mixed JSON, mobile, Unicode and traceback cases next.

## Watch an open pipe

Use `--batch-lines 1` when the producer may wait for a response after each line. This delivers each complete LF or CRLF line to stdout immediately. Cross-line grouping requires larger batches. Use e.g. `--batch-lines 32` for a busier feed. Default 1,024. An unfinished line waits for its delimiter or EOF. Output redirected with `-o` is published only on success.

```sh
some-command 2>&1 | ./tlog.exe --batch-lines 1
```

The same option works with `stats` and as `Options.BatchLines` in Go. Use a file session instead for repeated polling across processes.

## Read only new events

```sh
./tlog.exe examples/quickstart/retry.log --session demo --new
./tlog.exe examples/quickstart/retry.log --session demo --new --json
./tlog.exe --session demo --status
./tlog.exe --session demo --reset
```

With a new session the first call returns five events and a generation ID. The second emits no payload unless the file grew. `--json` puts poll metadata on stderr. Use `show FILE --lines 1-3 --session demo --generation ID` to verify previously delivered evidence. The cursor waits for LF. Use `--final` once a source is closed. Exit 5 reports incompatible state or a gap, exit 6 a lock problem. On rotation, inspect the old file and start a new session for the new file. See [recovery guarantees](docs/spec.md#incremental-cursors).

## Log directly from Go

```go
h := tlog.NewHandler(os.Stdout)
logger := slog.New(h).With("service", "orders")
logger.Info("response", "request_id", 7, "status", 504)
if err := h.Close(); err != nil {
    return err
}
```

Try `go run ./examples/direct`. The [example](examples/direct/main.go) writes structured events directly into the view encoder. Call `Flush` at a visibility boundary and check `Close` before shutdown. The writer remains yours. Read the [logging contract](docs/spec.md#structured-logging) before using it for persistent logs.

For the same ten deterministic requests through both handlers, run the following commands. Look for request 7, which returns 504. The next request has a different ID. [Reproduce all five comparisons](docs/logging.md), including nested attributes and immediate delivery.

```sh
go run ./examples/compare -case short -path json
go run ./examples/compare -case short -path direct
```

## Try the research experiment

In an isolated Python 3.10+ environment, run these commands from the project root. The first run may download the tokenizer vocabularies. The experiment generates all log records locally.

```sh
python -m pip install tiktoken==0.14.0
python benchmarks/experiments/http_ids/probe.py
```

Compare the output with the [recorded counts](benchmarks/experiments/http_ids/results.json). The probe compares raw JSON Lines with a shared template, an inline identifier table and an external mapping. It checks reconstruction on a fixed synthetic schema. It does not measure real-world compression, speed or model accuracy.

## Replay public logs

The [corpus guide](benchmarks/guides/corpora.md) lists ten sources, their stated data terms and the exact artifacts checked so far. The optional command below reads about 28 MB of pinned AWS and LogChunks data into memory. No installation beyond Python 3.10+ is required for this check.

```sh
python benchmarks/experiments/corpus/check.py --fetch
```

The reference replay reconstructed all 798 byte streams, including three that ended without a newline. This checks fixture preparation and append boundaries. The Go cursor has separate tests for appends, replay, partial records and gaps.

## Continue the work

Run `python scripts/check.py` from the source root for the local build, formatting, tests, documentation and incremental CLI checks. Build a private ZIP with `python scripts/package.py windows/amd64`. Development builds are unsigned. Only Windows x64 has been exercised locally. Release validation remains open.

- [Implementation brief](docs/build-prompt.md) covers scope, design decisions, delivery stages and acceptance tests.
- [Research notes](docs/research.md) explain the evidence, trade-offs and limitations.
- [Contributor and agent instructions](AGENTS.md) describe the current checks and documentation rules.
- [Contributing](CONTRIBUTING.md), [security](SECURITY.md), [roadmap](ROADMAP.md) and [changes](CHANGELOG.md).
- [Optional diagnostic tasks](benchmarks/evaluation/README.md) distinguish structural checks from model evaluation.

[MIT license](LICENSE) and [third-party notices](THIRD_PARTY.md). External datasets retain their own terms.
