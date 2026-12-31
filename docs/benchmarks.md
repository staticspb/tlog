# Measured behavior of the development preview

2026-12-31 · Windows x64 · Core i5-13600KF · Go 1.27.0 · Python 3.14.8 · tiktoken 0.14.0 · Node 26.10.0. The CLI was built with `-trimpath -ldflags "-s -w"`. These are local observations, not service-level commitments.

## Findings

For repetitive HTTP records, factoring constant fields on top of ordered columns saved more than the keys-only strategy. Repetition worked well on the heartbeat and repeated three-line example. The same strategy was ineffective for high-entropy identifiers and alternating AWS action/document lines. CI performance is mixed. Escaping untrusted terminal data can increase cost. A smaller view does not establish accurate diagnosis.

<!-- measurements -->
| Dataset | Split | o200k in | o200k out | Savings | cl100k in | cl100k out | Savings |
|---|---|---:|---:|---:|---:|---:|---:|
| http-1000 | development | 63,524 | 40,639 | 36.03% | 62,480 | 40,589 | 35.04% |
| http-3000 | development | 190,572 | 121,887 | 36.04% | 187,440 | 121,739 | 35.05% |
| tiny | development | 2 | 2 | 0.00% | 2 | 2 | 0.00% |
| heartbeat | development | 3,005 | 20 | 99.33% | 3,005 | 20 | 99.33% |
| entropy | development | 18,798 | 18,798 | 0.00% | 18,742 | 18,742 | 0.00% |
| mixed | development | 975 | 41 | 95.79% | 976 | 42 | 95.70% |
| aws-documents | development | 135,387 | 104,805 | 22.59% | 133,112 | 102,897 | 22.70% |
| aws-bulk | development | 149,387 | 149,387 | 0.00% | 146,112 | 146,112 | 0.00% |
| ci-01 | development | 16,590 | 15,905 | 4.13% | 16,108 | 16,134 | -0.16% |
| ci-02 | development | 20,953 | 20,665 | 1.37% | 20,431 | 20,944 | -2.51% |
| ci-03 | development | 24,086 | 22,757 | 5.52% | 22,454 | 22,404 | 0.22% |
| ci-04 | development | 28,876 | 36,342 | -25.86% | 26,476 | 36,605 | -38.26% |
| ci-05 | development | 38,167 | 32,503 | 14.84% | 38,152 | 32,379 | 15.13% |
| ci-06 | development | 36,247 | 32,832 | 9.42% | 37,953 | 36,312 | 4.32% |
| ci-07 | development | 19,127 | 17,724 | 7.34% | 18,586 | 18,037 | 2.95% |
| ci-08 | development | 14,806 | 14,387 | 2.83% | 14,586 | 14,596 | -0.07% |
| ci-09 | development | 10,404 | 10,212 | 1.85% | 10,167 | 10,179 | -0.12% |
| ci-10 | development | 12,061 | 11,670 | 3.24% | 11,926 | 11,939 | -0.11% |
| ci-11 | development | 18,730 | 18,475 | 1.36% | 19,242 | 19,210 | 0.17% |
| ci-12 | development | 23,185 | 21,779 | 6.06% | 22,847 | 21,613 | 5.40% |
| ci-13 | validation | 30,244 | 30,596 | -1.16% | 29,465 | 30,660 | -4.06% |
| ci-14 | validation | 24,050 | 22,591 | 6.07% | 23,031 | 22,761 | 1.17% |
| ci-15 | validation | 34,930 | 27,508 | 21.25% | 32,884 | 28,113 | 14.51% |
| ci-16 | validation | 22,718 | 22,768 | -0.22% | 21,953 | 22,554 | -2.74% |
| ci-17 | validation | 31,325 | 30,711 | 1.96% | 30,618 | 30,789 | -0.56% |
| ci-18 | validation | 15,886 | 15,419 | 2.94% | 15,708 | 15,725 | -0.11% |
| ci-19 | validation | 26,421 | 25,822 | 2.27% | 26,192 | 26,220 | -0.11% |
| ci-20 | validation | 15,512 | 15,031 | 3.10% | 15,310 | 15,323 | -0.08% |
| ci-21 | validation | 18,320 | 17,770 | 3.00% | 18,084 | 17,984 | 0.55% |
| ci-22 | validation | 8,483 | 7,989 | 5.82% | 8,003 | 7,917 | 1.07% |
| ci-23 | validation | 10,832 | 12,347 | -13.99% | 10,679 | 12,637 | -18.34% |
| ci-24 | validation | 14,228 | 13,306 | 6.48% | 13,857 | 13,588 | 1.94% |
| ci-25 | holdout | 24,419 | 25,945 | -6.25% | 24,030 | 25,877 | -7.69% |
| ci-26 | holdout | 50,238 | 55,447 | -10.37% | 45,966 | 56,037 | -21.91% |
| ci-27 | holdout | 13,066 | 11,390 | 12.83% | 12,836 | 11,388 | 11.28% |
| ci-28 | holdout | 5,715 | 5,540 | 3.06% | 5,520 | 5,532 | -0.22% |
| ci-29 | holdout | 8,664 | 8,424 | 2.77% | 8,426 | 8,411 | 0.18% |
| ci-30 | holdout | 6,980 | 6,845 | 1.93% | 6,923 | 7,001 | -1.13% |

| Encoding | Samples | Weighted savings | Mean | Median | Worst | Best | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| o200k_base | 38 | 11.85% | 9.56% | 3.03% | -25.86% | 99.33% | 6 |
| cl100k_base | 38 | 9.59% | 6.54% | 0.00% | -38.26% | 99.33% | 17 |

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
| 1 | 88.152 | 10.749 | 21.863 | 23.128 | 22.221 | 24,628 |
| 16 | 56.07 | 11.087 | 21.657 | 23.352 | 21.87 | 24,628 |
| 256 | 500.305 | 10.624 | 21.659 | 23.73 | 21.922 | 24,628 |
| 1024 | 1958.251 | 10.587 | 21.986 | 23.613 | 22.28 | 24,628 |
<!-- /measurements -->

## What was measured

- [Full machine results](../benchmarks/results.json) include SHA-256 input fingerprints, archive sizes, independent strategies and exact full-text counts. Every input passed byte restoration. The Go counters matched the reference on the recorded inputs and selected views. Counts cover the view and all its inline syntax, excluding additional conversations, retrieval and tool wrappers. This measures text cost only.
- Use the [public data attributions and exact pins](corpora.md). AWS synthetic data uses the first 1,000 documents both alone and paired with their indexing actions. LogChunks 1.0.0 (Brandt, Panichella and Beller, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)) contributes UTF-8 files of 1,024–131,072 bytes. Sort archive paths by SHA-256, then take the first qualifying file per project. Projects 1–12 informed design, 13–24 were validation, and 25–30 were held back until after algorithm changes. Reserve a fresh split for further tuning. No raw external logs are included.
- Synthetic HTTP cases reuse [the deterministic generator](../experiments/http_ids/probe.py). The fixed-template oracle there has extra knowledge of the exact schema. The CLI receives no such hint. The independent checker reconstructs every ordered JSON value from the selected HTTP views and records all 504 line positions. Several fixtures overlap or repeat by design. Weighted savings divide summed outputs by summed inputs, while mean and median weight each file equally.
- The HTTP comparison uses o200k_base on default library outputs, one run each. Raw JSONL is already minified. CSV and TOON 4.4.0 use parsed values. ctxfold 0.3.0 and Tokenfold 0.7.0 use the unchanged JSONL string. LogPare 0.1.0 returns a lossy summary. Its output for the 1,000-record fixture contained no literal 504. The check is specific to this fixture and configuration. Other tools' decoders, follow-up costs and model comprehension were not scored. Tokenfold produced a smaller representation on the 3,000-event fixture. Full options are in [the adapter](../benchmarks/compare.mjs).
- [Streaming data](../benchmarks/stream.json) uses a new local process for each call, one initial scan and 30 trials per condition with warm filesystem caches. History consists of 1 KiB identical LF lines. Each one-event poll appends 26 bytes. Bursts contain 64 events. Timing starts after the file closes. Bytes read are application reads of the source including continuity verification. The deterministic budgets are at most 8,192 bytes on idle and 24,576 plus twice the appended length for complete short updates.
- [Go microbenchmarks](../benchmarks/speed.txt) use three 300 ms runs with a 240,000-byte alternating JSONL fixture, no exact token scoring and an in-memory destination. Median automatic view throughput was 95.72 MB/s. Scalar direct logging took 825.3 ns per event and one allocation in the median run versus 601.4 ns and zero for the standard JSON handler. The handler batches output and the final partial flush is outside timing. These numbers do not measure durable writes. Reference review thresholds for subsequent work are 75 MB/s, at most two allocations for scalar logging and p95 under 50 ms for a small append on this host. Repeat a breach on an idle host before interpreting the cause. Stable runner calibration, peak RSS, CPU breakdown and a real model evaluation remain open.

## Reproduce

Use a disposable environment. Install the pinned Python tokenizer and the optional Node baselines once. Provide the two source files described in the corpus guide under `DATA_DIR`. Replace `DATA_DIR` with the directory path. The large stream run temporarily uses just over 1 GiB of disk. Test outputs below go to a new scratch directory.

```sh
go build -trimpath -ldflags "-s -w" -o tlog.exe ./cmd/tlog
python -m pip install tiktoken==0.14.0
npm ci --prefix benchmarks --ignore-scripts --no-audit --no-fund
mkdir -p .cache
python benchmarks/measure.py ./tlog.exe --local DATA_DIR --node benchmarks --output .cache/results.json
python benchmarks/stream.py ./tlog.exe --large --count 30 --output .cache/stream.json
go test -run "^$" -bench . -benchmem -benchtime=300ms -count=3 .
python benchmarks/report.py --check
```

On Windows create `.cache` with `New-Item -ItemType Directory -Force .cache`. For synthetic-only runs omit `--local` and `--node`. Only the full suite can refresh the report. After reviewing full results, replace both JSON inputs under benchmarks and run `python benchmarks/report.py`. Keep old evidence reproducible and document host or methodology changes.
