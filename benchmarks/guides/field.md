# Mixed-format log replay

Compare dev.5 with the Windows x64 executable from 26bb0c6 (dev.2). The [50-input regression suite](cli.md) is separate. These measurements cover 78 bounded public windows and the [16 synthetic lab cases](../../examples/README.md). All three families informed dev.5 tuning. Treat these as development measurements.

Sock Shop illustrates how a dictionary can work across services. Service and node names recur across nonadjacent CSV lines while timestamps and messages change. An inline dictionary keeps those names local to the current block. Repeating fields in mixed JSON also help. On several short inputs the header would cost more than it saves. The synthetic markers fixture expands because its forged directive requires quoting.

## Changes since dev.4

On the same 78 public windows with `o200k_base`, the default fell from 676,462 to 667,574 tokens. Seven windows cost more than in dev.4, with a maximum increase of 707 tokens. Exact selection fell from 656,055 to 653,205 tokens with one increase of one token. Four-poll payloads fell from 696,157 to 690,106 tokens with nine increases. Source hashes, polling boundaries and read volumes were unchanged. The dev.4 reference is benchmarks/data/field.json at edac8e8.

## What does the cursor save?

Resending history includes old events again. To isolate compression, compare **literal deltas** (`--strategy raw`) to automatic deltas on dev.5. Both runs use the same cursor rules, fresh sessions, safe escaping and normalized headers. They must read the same number of source bytes and emit the same source ranges. The dev.2 column answers a separate question about the change since the prior selector. The first column is a hypothetical resend of complete raw source lines without a cursor header.

## Results

Exact columns use the named tokenizer for block selection. Default uses the byte heuristic. The savings, growth counts and dictionary counts in each first table refer to exact selection. Percentages use sums of whole-text counts. The second table compares four polls per window, including an idle poll. Only payload text is counted. Neither model accuracy nor conversation overhead was measured.

<!-- measurements -->
| Family | Windows | Lines | Bytes | Four polls, bytes read |
|---|---:|---:|---:|---:|
| Elasticsearch | 24 | 1,142 | 867,545 | 2,906,100 |
| Sock Shop | 30 | 4,168 | 976,253 | 3,433,883 |
| Android | 24 | 9,823 | 782,708 | 2,748,812 |
| Public windows | 78 | 15,133 | 2,626,506 | 9,088,795 |
| Synthetic lab | 16 | 251 | 17,769 | 148,007 |

### o200k_base

| Family | Source | dev.2 exact | dev.5 default | dev.5 exact | Savings vs source | Grew vs source | Grew vs dev.2 | Dictionary blocks |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 255,058 | 145,301 | 138,570 | 137,139 | 46.23% | 0 | 0 | 9 |
| Sock Shop | 360,925 | 360,925 | 273,349 | 273,349 | 24.26% | 0 | 0 | 30 |
| Android | 292,147 | 276,366 | 255,655 | 242,717 | 16.92% | 0 | 0 | 22 |
| Public windows | 908,130 | 782,592 | 667,574 | 653,205 | 28.07% | 0 | 0 | 61 |
| Synthetic lab | 6,138 | 5,191 | 4,504 | 4,504 | 26.62% | 1 | 0 | 6 |

| Family | Resend history | Literal deltas | dev.2 deltas | dev.5 deltas | Saved vs literal | Saved vs dev.2 |
|---|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 604,606 | 256,325 | 150,086 | 146,034 | 43.03% | 2.70% |
| Sock Shop | 954,841 | 362,605 | 362,605 | 284,898 | 21.43% | 21.43% |
| Android | 777,255 | 293,492 | 277,807 | 259,174 | 11.69% | 6.71% |
| Public windows | 2,336,702 | 912,422 | 790,498 | 690,106 | 24.37% | 12.70% |
| Synthetic lab | 15,594 | 6,973 | 6,176 | 5,827 | 16.43% | 5.65% |

### cl100k_base

| Family | Source | dev.2 exact | dev.5 default | dev.5 exact | Savings vs source | Grew vs source | Grew vs dev.2 | Dictionary blocks |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 256,572 | 145,396 | 138,808 | 137,270 | 46.50% | 0 | 0 | 9 |
| Sock Shop | 361,444 | 361,444 | 272,895 | 272,895 | 24.50% | 0 | 0 | 30 |
| Android | 291,363 | 275,707 | 255,296 | 242,386 | 16.81% | 0 | 0 | 22 |
| Public windows | 909,379 | 782,547 | 666,999 | 652,551 | 28.24% | 0 | 0 | 61 |
| Synthetic lab | 6,347 | 5,400 | 4,505 | 4,505 | 29.02% | 1 | 0 | 6 |

| Family | Resend history | Literal deltas | dev.2 deltas | dev.5 deltas | Saved vs literal | Saved vs dev.2 |
|---|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 608,982 | 257,839 | 150,210 | 146,330 | 43.25% | 2.58% |
| Sock Shop | 956,299 | 363,124 | 363,124 | 284,537 | 21.64% | 21.64% |
| Android | 775,180 | 292,708 | 277,148 | 258,796 | 11.59% | 6.62% |
| Public windows | 2,340,461 | 913,671 | 790,482 | 689,663 | 24.52% | 12.75% |
| Synthetic lab | 16,128 | 7,182 | 6,385 | 5,906 | 17.77% | 7.50% |

### Individual lab examples

| Fixture | o200k input | dev.2 exact | dev.5 exact | cl100k input | dev.2 exact | dev.5 exact |
|---|---:|---:|---:|---:|---:|---:|
| build | 96 | 35 | 35 | 96 | 35 | 35 |
| gateway | 880 | 880 | 799 | 880 | 880 | 799 |
| java | 68 | 68 | 68 | 68 | 68 | 68 |
| kube | 563 | 362 | 362 | 563 | 362 | 362 |
| markers | 33 | 39 | 39 | 32 | 38 | 38 |
| mobile | 585 | 585 | 534 | 585 | 585 | 534 |
| out-of-order | 61 | 61 | 61 | 61 | 61 | 61 |
| postgres | 598 | 397 | 397 | 578 | 377 | 377 |
| python | 77 | 77 | 77 | 77 | 77 | 77 |
| redis | 460 | 221 | 221 | 460 | 221 | 221 |
| search | 813 | 813 | 689 | 813 | 813 | 689 |
| services | 561 | 561 | 401 | 571 | 571 | 402 |
| spans | 501 | 250 | 250 | 501 | 250 | 250 |
| syslog | 535 | 535 | 407 | 535 | 535 | 407 |
| tiny | 6 | 6 | 6 | 6 | 6 | 6 |
| unicode | 301 | 301 | 158 | 521 | 521 | 179 |
<!-- /measurements -->

## Sampling and verification

- Download the three named archives from the [credited records](corpora.md) into a private data directory. Their combined download is about 421 MB. The [loader](../tools/field.py) checks the complete SHA-256 pins in the [machine report](../data/field.json) before streaming members. It never extracts an archive to disk. No third-party log text is included here.
- Elasticsearch uses the first 24 consecutive 1 MiB regions of `elasticsearch/elasticsearch.log`. Start at byte zero for the first region and immediately after the first LF for later regions. Keep up to 32 KiB ending at an LF, or the entire first record if longer. The sample is concentrated near the start of one large file.
- For the ZIP archives, sort member paths by SHA-256 of their UTF-8 names. Take distinct UTF-8 prefixes through the last LF within 32 KiB, requiring at least 16 KiB from members at least 32 KiB long. Use 30 `/logs.csv` files for Sock Shop and 24 `.txt` files for Android. CSV headers remain in place. Physical lines may cut across logical records. No assumption of independent incidents, subsystem balance or random population sampling is justified.
- Each version packs, verifies and unpacks every window. The harness checks bytes, one middle evidence line by generation, and the byte and line boundaries of every poll. It appends the first third, polls unchanged, appends everything except the final LF, then supplies that LF. The raw resend column sends all complete physical lines available at each poll. Idle deltas are empty. Each emitted delta includes its header with the random generation ID normalized to `0123456789abcdef`. Read totals include continuity checks. No full conversation, response or follow-up retrieval is included.
- Python tiktoken 0.14.0 independently counts both views and checks current CLI stats against raw and selected counts. Every selected dictionary in these samples is expanded independently against its original byte span, including the 1,542-line two-block example. The sample checker accepts JSON-compatible definitions. The Go tests cover Go quoting generally. The `basic` strategy check compares its bytes to the prior version's automatic mode. Full restoration for every possible view strategy is outside this test. Use the archive for that guarantee.

## Throughput trade-off

Timings varied substantially on the local Windows host. In the [full run](../data/speed.txt) the CSV fixture reached a median 74 MB/s. A [separate run](../data/field_modes.txt) with 500 ms trials reached 226 MB/s on that same path. In this separate run basic mode reached 127 MB/s on CSV and 168 MB/s on syslog, while automatic selection reached 104 MB/s on syslog. These runs are too noisy for a reliable speed ranking. On CSV, automatic selection allocated about 400 KB in 47 allocations per operation compared with 366 KB in 30 allocations for basic. Allocated bytes are cumulative and do not measure peak resident memory.

## Reproduce

Follow the [build and environment instructions](cli.md). The field experiment needs no Node tools. Put the three checked archives in DATA_DIR. Keep both executables and the tokenizer caches local. PREVIOUS_BINARY must be dev.2 (26bb0c6) because this experiment checks basic mode against the last automatic selector without dictionaries. The [direct logging experiment](../../docs/logging.md) uses a separate baseline.

```sh
python benchmarks/tools/field.py ./tlog.exe --previous PREVIOUS_BINARY --local DATA_DIR --output .cache/field.json
python benchmarks/report.py --check
```

Compare the new file with benchmarks/data/field.json before replacing it. The second command checks the committed reports offline. For the paired [baseline speed log](../data/field_previous.txt), copy field_bench_test.go and examples/lab into a disposable copy of 26bb0c6 and run `go test -run "^$" -bench "^BenchmarkField$" -benchmem -benchtime=300ms -count=3 .` in each tree. For the separate run use `go test -run "^$" -bench "Benchmark(Field|Basic)$" -benchmem -benchtime=500ms -count=3 .` on dev.3. Each input repeats an owned example to just under 32 KiB. Compare medians to the [current timings](cli.md). These in-memory throughput tests exclude tokenization and file I/O. Use `--strategy basic` for the previous automatic grouping behavior.
