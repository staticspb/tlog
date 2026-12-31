# Early design evidence

Research date 2026-12-31. This is a source review and one local synthetic experiment. No competing executable, production compressor, real log corpus or diagnostic model was evaluated here. Recheck the linked sources and pin versions before a benchmark.

## What to build first

Give an agent a shorter view that preserves order and literal evidence, then let it check a specific occurrence against the original. The acceptance test should ask which request first timed out, which service handled it and whether that same request recovered. The answer should cite verifiable source locations. A smaller prompt alone cannot answer whether a model diagnoses the failure correctly.

### Existing work and implications

| Source | Implication for the design |
|---|---|
| [ctxfold](https://github.com/antrixy/ctxfold) and [Tokenfold](https://github.com/snchimata/tokenfold) | Both describe reversible transformations. Reversibility alone is a weak differentiator. Check their exact reconstruction contract, fallback and readable output against the same bytes. |
| [LogPare](https://github.com/logpare/logpare) and [Drain3](https://github.com/logpai/Drain3) | Online template mining can find repetition. Check whether rare parameter values inside a frequent pattern remain visible and whether counts hide ordering. |
| [TOON](https://github.com/toon-format/toon) | Use uniform rows as a strong baseline, then introduce schema drift, nesting and duplicate keys. Separate value equality from original spelling and whitespace. |
| [RTK](https://github.com/rtk-ai/rtk), [LogDx-CI paper](https://arxiv.org/abs/2605.28876) and [benchmark](https://github.com/eyuansu62/LogDx) | Evaluate CI failures with simple tail and keyword windows too. Pin the corpus and scoring revision. Keep the diagnosis rubric hidden from the compressor. |
| [LogZip](https://github.com/logpai/logzip), [LogShrink](https://github.com/IntelligentDDS/LogShrink), [LogFold paper](https://arxiv.org/abs/2603.20618) and [CLP](https://github.com/y-scope/clp) | Study repeated structure, variable fields and retrieval. Storage measurements use bytes. Count the text an agent actually receives separately. |
| [OpenTelemetry logs](https://opentelemetry.io/docs/specs/otel/logs/data-model/) | Preserve the distinction between observed time and event time, as well as trace, span, severity, body, resource and attributes when available. |
| [LogHub](https://github.com/logpai/loghub#license) | The maintainers describe research and academic use and warn about unsanitized data. Check rights per dataset and retain acquisition metadata. Keep raw data out of distributable fixtures. |
| [PowerShell redirection](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_redirection) | Byte handling depends on shell version and stream merging. Use explicit input and output paths for the reference round trip. Test actual pipelines separately. |

### Language and name

Choose Go for the first implementation. A standard [slog.Handler](https://pkg.go.dev/log/slog#Handler) gives existing Go callers a direct path from logging calls to the encoder. The [handler guide](https://go.dev/s/slog-handler-guide) covers concurrency and grouping. The logger discards errors returned by Handle, so the adapter needs an observable error path and explicit flushing. Existing applications in other languages can start with pipes and files.

Rust offers a comparable [tracing layer](https://docs.rs/tracing-subscriber/latest/tracing_subscriber/layer/trait.Layer.html) and fine control of memory without a tracing garbage collector. Reconsider it if measured latency, peak memory or a concrete native embedding requirement warrants the added implementation work. No comparative speed claims follow from this choice. Both [Go](https://github.com/tiktoken-go/tokenizer) and [Rust](https://github.com/zurawiki/tiktoken-rs) have tokenizer candidates. Check parity against [tiktoken](https://github.com/openai/tiktoken), vocabulary redistribution, executable size and offline startup before choosing a runtime dependency.

Keep TLOG provisional. [Terminal session recording](https://scribery.github.io/tlog/), a [Go logging package](https://pkg.go.dev/tlog.app/go/tlog) and a [Rust crate](https://docs.rs/tlog/latest/tlog/) already use the name. These findings concern discovery and collisions. They do not establish trademark status.

## When does an ID dictionary help?

The [probe](../benchmarks/experiments/http_ids/probe.py) emits deterministic, minified ASCII JSON Lines with an LF after each record. Each group of 1,000 events contains 990 successes and ten HTTP 504 responses. The first timeout is event 50. The larger case repeats the same 1,000 IDs across three passes. It models ID reuse, without modeling a retry outcome.

The four texts are the original, a literal template with ordered values, the same structure with an embedded ID table, and a view with a separate ID table. Counts include the instructions, template and any inline table. Each entire string is encoded once as ordinary text. Assertions reconstruct all generated records exactly, using the separate table only for the final variant. The table below transcribes the [saved counts](../benchmarks/experiments/http_ids/results.json).

| Encoding | Events | Unique IDs | JSONL | Template | Inline IDs | External IDs, view only |
|---|---:|---:|---:|---:|---:|---:|
| o200k_base | 1 | 1 | 66 | 105 | 125 | 100 |
| o200k_base | 1,000 | 1,000 | 63,524 | 27,212 | 29,618 | 10,091 |
| o200k_base | 3,000 | 1,000 | 190,572 | 81,484 | 49,620 | 30,093 |
| cl100k_base | 1 | 1 | 65 | 104 | 124 | 99 |
| cl100k_base | 1,000 | 1,000 | 62,480 | 27,182 | 29,573 | 10,090 |
| cl100k_base | 3,000 | 1,000 | 187,440 | 81,396 | 49,575 | 30,092 |

For 1,000 unique IDs the template saved 57.2% on o200k_base and 56.5% on cl100k_base. The inline table cost extra. At three uses per ID the inline table saved another 39.1% relative to the template on o200k_base. A single event grew under every transformation. Keep raw text as a candidate and measure each complete representation.

This probe assumes one known template and simple field values. It excludes format discovery, framing, integrity checks, indexing, agent wrappers and retrieval. The external view excludes the mapping cost and cannot reveal the original IDs on its own. No conclusion about real diagnostic accuracy or production savings follows from this experiment.

### Reproduce

Use Python 3.10+ in an isolated environment. The recorded run used Python 3.14 on Windows x64. The first run of the reference tokenizer may fetch vocabulary assets. Preload them in a trusted environment for offline work. The probe uses synthetic data only.

```sh
python -m pip install tiktoken==0.14.0
python benchmarks/experiments/http_ids/probe.py
```

Compare parsed JSON with the saved counts. Keep assertions enabled. The research dependency is separate from the future CLI.
