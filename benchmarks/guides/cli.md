# CLI measurements for dev.3

The dev.5 replay matched dev.4 on all 50 token-selected inputs with both encodings. For the recorded direct logging results use the [dev.4 logging guide](../../docs/logging.md). This page records the prior CLI and timing baseline at e170403. Replaying dev.4 preserved selected token counts on all 50 inputs and the full 94-case mixed-format report rows, including 16 lab cases. The current Go microbenchmark `BenchmarkWriterBatch` times complete 256-record batches, including the final drain. The historical single-event timing below excludes that drain. Keep the units and revisions separate.

2026-12-31 · Windows x64 · Core i5-13600KF · Go 1.27.0 · Python 3.14.8 · tiktoken 0.14.0 · Node 26.10.0. The CLI was built with `-trimpath -buildvcs=false -ldflags "-s -w"`. These are local observations, not service-level commitments.

## What survives compression?

For a question like “Which requests timed out?”, check the evidence a representation retains. On the same 1,000 synthetic HTTP events, the original JSONL used 63,524 `o200k_base` tokens.

| Output | Tokens | What the check established |
|---|---:|---|
| TLOG dev.3, token-selected view | 40,639 | The checker recovered all ordered event values and found all ten `504` responses at their original positions. |
| LogPare 0.1.0, default summary | 1,468 | The summary contained no literal `504`. This test did not inspect other formats or follow-up retrieval. |

A summary is useful for counting recurring patterns. To verify the sequence of individual requests, retain the ordered events and the source file. This comparison measures one fixture and two specific outputs. It cannot establish model accuracy or rank algorithms across datasets. See the [full comparison](#synthetic-http-views-by-information-contract) and [method](#what-was-measured).

## Findings

On the 50-input regression suite, dev.3 improves both AWS representations over 26bb0c6. The o200k_base change is concentrated in those two overlapping inputs. Two inputs still grew relative to raw text on o200k_base, and eleven grew on cl100k_base. The [mixed-format replay](field.md) covers three additional public families, four-poll sessions and 16 offline examples.

For repetitive HTTP records, factoring constant fields on top of ordered columns saved more than the keys-only strategy. Repetition worked well on the heartbeat and repeated three-line example. High-entropy identifiers still resist compression. Local dictionaries can now reuse fields across alternating AWS action and document lines. CI performance is mixed. Escaping untrusted terminal data can increase cost. A smaller view does not establish accurate diagnosis.

<!-- measurements -->
| Dataset | Split | o200k in | o200k out | Savings | cl100k in | cl100k out | Savings |
|---|---|---:|---:|---:|---:|---:|---:|
| http-1000 | development | 63,524 | 40,639 | 36.03% | 62,480 | 40,589 | 35.04% |
| http-3000 | development | 190,572 | 121,887 | 36.04% | 187,440 | 121,739 | 35.05% |
| tiny | development | 2 | 2 | 0.00% | 2 | 2 | 0.00% |
| heartbeat | development | 3,005 | 20 | 99.33% | 3,005 | 20 | 99.33% |
| entropy | development | 18,798 | 18,798 | 0.00% | 18,742 | 18,742 | 0.00% |
| mixed | development | 975 | 41 | 95.79% | 976 | 42 | 95.70% |
| aws-documents | development | 135,387 | 80,563 | 40.49% | 133,112 | 80,398 | 39.60% |
| aws-bulk | development | 149,387 | 83,861 | 43.86% | 146,112 | 83,678 | 42.73% |
| ci-01 | development | 16,590 | 15,537 | 6.35% | 16,108 | 15,786 | 2.00% |
| ci-02 | development | 20,953 | 20,168 | 3.75% | 20,431 | 20,453 | -0.11% |
| ci-03 | development | 24,086 | 20,754 | 13.83% | 22,454 | 20,397 | 9.16% |
| ci-04 | development | 28,876 | 23,491 | 18.65% | 26,476 | 24,398 | 7.85% |
| ci-05 | development | 38,167 | 32,503 | 14.84% | 38,152 | 32,379 | 15.13% |
| ci-06 | development | 36,247 | 32,832 | 9.42% | 37,953 | 36,312 | 4.32% |
| ci-07 | development | 19,127 | 17,671 | 7.61% | 18,586 | 17,998 | 3.16% |
| ci-08 | development | 14,806 | 14,387 | 2.83% | 14,586 | 14,596 | -0.07% |
| ci-09 | development | 10,404 | 10,075 | 3.16% | 10,167 | 10,042 | 1.23% |
| ci-10 | development | 12,061 | 11,645 | 3.45% | 11,926 | 11,922 | 0.03% |
| ci-11 | development | 18,730 | 18,475 | 1.36% | 19,242 | 19,210 | 0.17% |
| ci-12 | development | 23,185 | 21,779 | 6.06% | 22,847 | 21,613 | 5.40% |
| ci-13 | validation | 30,244 | 30,596 | -1.16% | 29,465 | 30,660 | -4.06% |
| ci-14 | validation | 24,050 | 22,591 | 6.07% | 23,031 | 22,761 | 1.17% |
| ci-15 | validation | 34,930 | 27,508 | 21.25% | 32,884 | 28,113 | 14.51% |
| ci-16 | validation | 22,718 | 22,768 | -0.22% | 21,953 | 22,554 | -2.74% |
| ci-17 | validation | 31,325 | 30,537 | 2.52% | 30,618 | 30,616 | 0.01% |
| ci-18 | validation | 15,886 | 15,419 | 2.94% | 15,708 | 15,725 | -0.11% |
| ci-19 | validation | 26,421 | 25,822 | 2.27% | 26,192 | 26,220 | -0.11% |
| ci-20 | validation | 15,512 | 15,031 | 3.10% | 15,310 | 15,323 | -0.08% |
| ci-21 | validation | 18,320 | 17,770 | 3.00% | 18,084 | 17,984 | 0.55% |
| ci-22 | validation | 8,483 | 7,832 | 7.67% | 8,003 | 7,767 | 2.95% |
| ci-23 | validation | 10,832 | 10,405 | 3.94% | 10,679 | 10,704 | -0.23% |
| ci-24 | validation | 14,228 | 13,306 | 6.48% | 13,857 | 13,588 | 1.94% |
| ci-25 | validation | 24,419 | 23,541 | 3.60% | 24,030 | 23,473 | 2.32% |
| ci-26 | validation | 50,238 | 38,116 | 24.13% | 45,966 | 38,719 | 15.77% |
| ci-27 | validation | 13,066 | 11,390 | 12.83% | 12,836 | 11,388 | 11.28% |
| ci-28 | validation | 5,715 | 5,403 | 5.46% | 5,520 | 5,397 | 2.23% |
| ci-29 | validation | 8,664 | 8,302 | 4.18% | 8,426 | 8,292 | 1.59% |
| ci-30 | validation | 6,980 | 6,845 | 1.93% | 6,923 | 7,001 | -1.13% |
| ci-31 | holdout | 14,325 | 13,934 | 2.73% | 14,121 | 14,134 | -0.09% |
| ci-32 | holdout | 10,006 | 9,893 | 1.13% | 9,912 | 10,036 | -1.25% |
| ci-33 | holdout | 28,261 | 26,267 | 7.06% | 27,580 | 25,932 | 5.98% |
| ci-34 | holdout | 23,184 | 19,099 | 17.62% | 21,585 | 19,247 | 10.83% |
| ci-35 | holdout | 41,651 | 39,024 | 6.31% | 39,984 | 39,197 | 1.97% |
| ci-36 | holdout | 15,961 | 15,505 | 2.86% | 15,721 | 15,720 | 0.01% |
| ci-37 | holdout | 32,104 | 29,716 | 7.44% | 31,487 | 30,197 | 4.10% |
| ci-38 | holdout | 38,429 | 31,713 | 17.48% | 36,055 | 32,032 | 11.16% |
| ci-39 | holdout | 45,865 | 45,466 | 0.87% | 46,335 | 46,241 | 0.20% |
| ci-40 | holdout | 31,165 | 28,899 | 7.27% | 30,843 | 29,211 | 5.29% |
| ci-41 | holdout | 42,662 | 21,443 | 49.74% | 42,603 | 21,604 | 49.29% |
| ci-42 | holdout | 29,650 | 28,776 | 2.95% | 29,179 | 28,865 | 1.08% |

| Encoding | Samples | Weighted savings | Mean | Median | Worst | Best | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| o200k_base | 50 | 20.27% | 13.53% | 6.07% | -1.16% | 99.33% | 2 |
| cl100k_base | 50 | 17.71% | 10.60% | 1.98% | -4.06% | 99.33% | 11 |

### Paired comparison against 26bb0c6

| Inputs | Encoding | Original | Previous | Current | Current vs original | Grew vs original |
|---|---|---:|---:|---:|---:|---:|
| Original suite (38) | o200k_base | 1,186,913 | 1,008,078 | 918,310 | 22.63% savings | 2 |
| Original suite (38) | cl100k_base | 1,160,282 | 1,011,534 | 926,601 | 20.14% savings | 9 |
| Previous CI holdout (6) | o200k_base | 109,082 | 93,597 | 93,597 | 14.20% savings | 0 |
| Previous CI holdout (6) | cl100k_base | 103,701 | 94,270 | 94,270 | 9.09% savings | 1 |
| Historical CI holdout (12) | o200k_base | 353,263 | 309,735 | 309,735 | 12.32% savings | 0 |
| Historical CI holdout (12) | cl100k_base | 345,405 | 312,416 | 312,416 | 9.55% savings | 2 |
| All CI (42) | o200k_base | 978,526 | 882,234 | 882,234 | 9.84% savings | 2 |
| All CI (42) | cl100k_base | 953,818 | 893,807 | 893,807 | 6.29% savings | 11 |
| Full suite (50) | o200k_base | 1,540,176 | 1,317,813 | 1,228,045 | 20.27% savings | 2 |
| Full suite (50) | cl100k_base | 1,505,687 | 1,323,950 | 1,239,017 | 17.71% savings | 11 |

### Synthetic HTTP views by information contract

| Representation | 1,000 events | 3,000 events |
|---|---:|---:|
| input | 63,524 | 190,572 |
| runs | 63,524 | 190,572 |
| rows | 47,600 | 142,783 |
| auto | 40,639 | 121,887 |
| selected | 40,639 | 121,887 |
| csv | 45,280 | 135,812 |
| toon | 47,284 | 141,816 |
| ctxfold | 63,524 | 190,572 |
| tokenfold | 63,524 | 89,530 |
| logpare_summary | 1,468 | 1,468 |

### Append latency including a fresh CLI process

| History MiB | Initial ms | Idle p50 ms | One p50 ms | One p95 ms | Burst p50 ms | Max bytes read for one |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 20.018 | 7.035 | 16.876 | 18.015 | 16.901 | 24,628 |
| 16 | 32.924 | 7.025 | 16.155 | 17.219 | 15.596 | 24,628 |
| 256 | 242.526 | 6.584 | 16.307 | 17.152 | 16.016 | 24,628 |
| 1024 | 894.686 | 6.638 | 15.98 | 17.288 | 16.415 | 24,628 |

### Median in-memory microbenchmarks

| Workload | Runs | MB/s | ns/op | Bytes allocated/op | Allocations/op |
|---|---:|---:|---:|---:|---:|
| BenchmarkEngine/auto | 3 | 139.88 | 1,715,700.0 | 1,327,481.0 | 8,061.0 |
| BenchmarkTerminal/auto | 3 | 49.09 | 893,163.0 | 629,368.0 | 51.0 |
| BenchmarkWriter/direct | 3 | – | 849.4 | 513.0 | 1.0 |
| BenchmarkWriter/json | 3 | – | 358.8 | 0.0 | 0.0 |
| BenchmarkField/services | 3 | 74.24 | 431,315.0 | 399,617.0 | 47.0 |
| BenchmarkField/search | 3 | 66.65 | 475,998.0 | 432,260.0 | 542.0 |
| BenchmarkField/syslog | 3 | 96.5 | 333,507.0 | 392,435.0 | 39.0 |
<!-- /measurements -->

## What was measured

- [Full machine results](../data/results.json) include SHA-256 input fingerprints, archive sizes, independent strategies and exact full-text counts. Every input passed byte restoration. The Go counters matched the reference on the recorded inputs and selected views. Counts cover the view and all its inline syntax, excluding additional conversations, retrieval and tool wrappers. This measures text cost only.
- Use the [public data attributions and exact pins](corpora.md). AWS synthetic data uses the first 1,000 documents both alone and paired with their indexing actions. LogChunks 1.0.0 (Brandt, Panichella and Beller, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)) contributes UTF-8 files of 1,024–131,072 bytes. Sort archive paths by SHA-256, then take the first qualifying file per project. Projects 1–12 informed the terminal design. Projects 13–30 are validation data including the old holdout. Projects 31–42 were reserved until the new candidate was implemented. Reference checking on project 33 revealed a mismatch on indented blank lines. The CLI token splitter was corrected for both encodings. Split labels record the original dev.2 experiment. All projects are now regression data. Reserve a fresh split for further tuning. No raw external logs are included.
- Synthetic HTTP cases reuse [the deterministic generator](../experiments/http_ids/probe.py). The fixed-template oracle there has extra knowledge of the exact schema. The CLI receives no such hint. The independent checker reconstructs every ordered JSON value from the selected HTTP views and records all 504 line positions. Several fixtures overlap or repeat by design. Weighted savings divide summed outputs by summed inputs, while mean and median weight each file equally.
- The HTTP comparison uses o200k_base on default library outputs, one run each. Raw JSONL is already minified. CSV and TOON 4.4.0 use parsed values. ctxfold 0.3.0 and Tokenfold 0.7.0 use the unchanged JSONL string. LogPare 0.1.0 returns a lossy summary. Its output for the 1,000-record fixture contained no literal 504. The check is specific to this fixture and configuration. Other tools' decoders, follow-up costs and model comprehension were not scored. Tokenfold produced a smaller representation on the 3,000-event fixture. Full options are in [the adapter](../baselines/compare.mjs).
- [Streaming data](../data/stream.json) uses a new local process for each call, one initial scan and 30 trials per condition with warm filesystem caches. History consists of 1 KiB identical LF lines. Each one-event poll appends 26 bytes. Bursts contain 64 events. Timing starts after the file closes. Bytes read are application reads of the source including continuity verification. The deterministic budgets are at most 8,192 bytes on idle and 24,576 plus twice the appended length for complete short updates.
- [Go microbenchmarks](../data/speed.txt) use three 300 ms runs with a 240,000-byte alternating JSONL fixture, no exact token scoring and an in-memory destination. The terminal test uses 1,024 colorized progress lines. Scalar direct logging remains slower than standard JSON in this workload. The handler batches output and the final partial flush is outside timing. These numbers do not measure durable writes. Reference review thresholds for subsequent work are 75 MB/s on the alternating JSON fixture, at most two allocations for scalar logging and p95 under 50 ms for a small append on this host. Repeat a breach on an idle host before interpreting the cause. Stable runner calibration, peak RSS, CPU breakdown and a real model evaluation remain open.

## Reproduce

Use a disposable environment. Build revision `26bb0c6` separately with the same Go flags as below. Replace `PREVIOUS_BINARY` with the resulting executable path. The paired outputs in the report were measured using the unmodified Windows portable executable for that revision. Install the pinned Python tokenizer and the optional Node baselines once. Provide the two source files described in the corpus guide under `DATA_DIR`. Replace `DATA_DIR` with the directory path. The large stream run temporarily uses just over 1 GiB of disk. Test outputs below go to a new scratch directory.

```sh
go build -trimpath -buildvcs=false -ldflags "-s -w" -o tlog.exe ./cmd/tlog
python -m pip install tiktoken==0.14.0
npm ci --prefix benchmarks/baselines --ignore-scripts --no-audit --no-fund
mkdir -p .cache
python benchmarks/tools/measure.py ./tlog.exe --local DATA_DIR --node benchmarks/baselines --previous PREVIOUS_BINARY --output .cache/results.json
python benchmarks/tools/stream.py ./tlog.exe --large --count 30 --output .cache/stream.json
go test -run "^$" -bench . -benchmem -benchtime=300ms -count=3 .
python benchmarks/report.py --check
```

On Windows create `.cache` with `New-Item -ItemType Directory -Force .cache`. For synthetic-only runs omit `--local`, `--previous` and `--node`. Only the full suite can refresh the report. After reviewing full results, replace results.json, stream.json and speed.txt under benchmarks/data and run `python benchmarks/report.py`. Refresh the [field report](field.md) separately. Keep old evidence reproducible and document host or methodology changes.
