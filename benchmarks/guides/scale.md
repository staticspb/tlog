# Large logs

[All comparisons](../README.md) · [Offline explorer](../index.html) · [Source credits](corpora.md)

The primary measurement asks how many tokens an agent would receive if it inspected every selected line through bounded requests. The continuous test asks whether the public Go library can read one large file without requiring application-level splitting. They have different boundaries and different units.

![Token usage on the complete log selections](../charts/volume.svg)

<!-- measurements -->
| Collection | Files | Physical lines | Source bytes | View bytes | Requests |
|---|---:|---:|---:|---:|---:|
| Elasticsearch | 1 | 14,001,234 | 8,565,304,619 | 2,436,463,291 | 4,088 |
| Android | 1,012 | 9,971,165 | 1,221,599,973 | 1,021,860,072 | 1,427 |
| Sock Shop | 30 | 2,592,696 | 680,133,880 | 454,855,504 | 338 |
| Combined | 1,043 | 26,565,095 | 10,467,038,472 | 3,913,178,867 | 5,853 |

### o200k_base

| Collection | Original | View | Tokens saved | Weighted savings | Median per request | Worst | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 2,645,640,764 | 1,146,341,994 | 1,499,298,770 | 56.67% | 58.84% | 8.22% | 0 |
| Android | 474,956,568 | 403,415,081 | 71,541,487 | 15.06% | 7.78% | -1.55% | 23 |
| Sock Shop | 258,120,255 | 191,336,882 | 66,783,373 | 25.87% | 25.54% | 15.36% | 0 |
| Combined | 3,378,717,587 | 1,741,093,957 | 1,637,623,630 | 48.47% | – | – | 23 |

### cl100k_base

| Collection | Original | View | Tokens saved | Weighted savings | Median per request | Worst | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 2,665,335,845 | 1,145,833,064 | 1,519,502,781 | 57.01% | 59.22% | 8.31% | 0 |
| Android | 474,349,463 | 403,039,731 | 71,309,732 | 15.03% | 7.77% | -1.68% | 23 |
| Sock Shop | 258,138,062 | 190,805,132 | 67,332,930 | 26.08% | 25.80% | 15.61% | 0 |
| Combined | 3,397,823,370 | 1,739,677,927 | 1,658,145,443 | 48.80% | – | – | 23 |

### One continuous Go call

Elasticsearch covered 14,001,234 lines in one call. Output fell from 8,565,304,619 to 2,434,363,480 bytes (71.58% saved). The median of three runs was 38.54 seconds (211.9 MiB/s). The highest of 1,530 samples of Go heap objects was 3.64 MiB. The source digest and line count match the independent CLI replay.
<!-- /measurements -->

## Estimate input costs

Open the [calculator](../index.html) locally. Select the closest workload and tokenizer. Enter your uncached price in USD per million tokens and the original log tokens you actually send. Leave volume blank for the measured input. If your agent already filters logs, use only the tokens remaining after filtering.

Estimated savings equal original billed log tokens × (1 − view tokens / original tokens) × price per million ÷ 1,000,000. The README scales this ratio to two hypothetical volumes. They assume the same mix and chunking. The benchmark measures token counts offline. The example rate is illustrative. The calculator excludes cache discounts, variable pricing, output, extra calls and local compute. A fresh file may compress differently.

## What changed since dev.4?

The default CLI used the same three archives, request limits and reference tokenizers in both versions. The [current counts](../data/scale.json) match the source hashes, line counts, request counts and input token totals at edac8e8 (benchmarks/data/scale.json). These collections were used to develop the selector. They are not a blind evaluation.

| Collection | dev.4 saved | dev.5 saved | Additional tokens saved |
|---|---:|---:|---:|
| Elasticsearch | 12.21% | 56.67% | 1,176,348,585 |
| Android | 14.49% | 15.06% | 2,725,840 |
| Sock Shop | 25.84% | 25.87% | 80,858 |
| Combined | 13.57% | 48.47% | 1,179,155,283 |

These figures use `o200k_base`. Elasticsearch accounts for most of the gain. Its JSON objects switch schemas frequently. Earlier defaults grouped neighboring rows with matching keys and stopped looking for repeated text across the block. The new selector also prices a dictionary against those short tables, including the definitions in the cost. This saves recurring phrases even when their source lines are far apart within the block. Short labels before numbers can now qualify too. Whitespace-only aliases are excluded.

The view carries the mapping locally, so an agent needs the [entire block](../../docs/cli.md#keep-context-across-agent-calls). The original line remains available via `show`. For less repetitive logs, measure a representative sample. In particular, the median Android chunk saved much less than the weighted total. The [short-window results](field.md#changes-since-dev4) include individual regressions against dev.4.

## Speed and allocation costs

The continuous Elasticsearch run stayed close to the historical dev.4 median of 212.2 MiB/s at 211.9 MiB/s for dev.5. Output changed from 6,996,936,303 to 2,434,363,480 bytes. Peak sampled Go heap objects rose from 3.46 to 3.64 MiB. The three new times ranged from 37.56 to 41.61 seconds. This comparison does not establish a full-stream speedup.

We also ran five alternating pairs of in-memory tests with the same Go 1.27.0 toolchain on Windows x64 after token scoring finished. These are medians in decimal MB/s and allocations per complete operation. [Raw trials](../data/selector-speed.txt) include time and cumulative allocated bytes. The first three cases process 4,000 synthetic JSON lines. The remaining cases repeat local fixtures to just under 32 KiB. None include token counting.

| Workload | dev.4 MB/s | dev.5 MB/s | dev.4 allocs | dev.5 allocs |
|---|---:|---:|---:|---:|
| JSON, raw | 606.02 | 1,238.31 | 70 | 34 |
| JSON, rows | 151.66 | 187.96 | 8,041 | 36 |
| JSON, auto | 168.08 | 181.68 | 8,059 | 56 |
| services | 166.57 | 268.67 | 47 | 47 |
| search | 70.33 | 103.50 | 542 | 104 |
| syslog | 63.74 | 77.48 | 39 | 39 |

To repeat, compile each revision with `go test -c -o bench.exe .` at the repository root. Run the command below in each tree five times, switching which tree goes first after each pair. Start with edac8e8. Compare medians and inspect variation across trials.

```sh
./bench.exe '-test.run=^

We verified the SHA-256 of every original archive before reading members. See [the recorded pins and counts](../data/scale.json) and the [catalog](corpora.md) for authors and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) data terms. No individual external log entries are distributed.

- [Elasticsearch server logs](https://zenodo.org/records/10516227) contribute the entire `elasticsearch/elasticsearch.log` member of `elasticsearch.tar.gz`. It dominates total volume.
- [RCAEval v2](https://zenodo.org/records/14590730) contributes all 30 `/logs.csv` members of `RE3-SS.zip`, including headers. Other RCAEval archives, labels and metrics are excluded.
- [ABRLog](https://zenodo.org/records/21892365) contributes every `.txt` member of `ABRLog_Dataset.zip`, including small reports.

ZIP members are read in lexical path order. Collection hashes cover concatenated source bytes in that order. No files are merged for scoring. Every input byte is retained, including repeated messages, blank lines and unterminated tails. A line is a physical line, not necessarily a complete logical event. There is no deduplication. The [78-window study](field.md) overlaps this data and must not be added to it.

## How to read the numbers

Each request contains the longest prefix ending in LF within 2 MiB, or the entire remaining tail below that limit. A fresh dev.5 CLI receives those original bytes on stdin with automatic byte selection. Each request starts at line 1. A production agent needs the source and request offset for global citations. The encoder still uses bounded internal blocks. The reference counts the **complete original and delivered text for the same request** with tiktoken 0.14.0 and special tokens disabled. The 1 MiB limit of `stats` does not apply to this external measurement.

Weighted savings divide total tokens saved by total source tokens. Medians give each request equal weight, even a tiny final tail. Negative savings mean growth. Escaping unsafe text and using bytes for candidate selection can increase token cost. The results do not include chat wrappers, tool metadata, follow-up retrieval, model processing or response quality. The 2 MiB cap is a benchmark parameter, not a suggested model context size.

The [continuous test](../stream/main.go) runs `tlog.View` once with default options and hashes the output. It covers the same Elasticsearch bytes, preserves line numbering across blocks and does not tokenize. Its output size may differ from the sum of separately rendered requests. The [local measurement](../data/continuous.json) includes gzip inflation, input and output hashing, parsing and rendering. Archive verification and program startup occur before timing. The destination is a hash writer. The report uses three fresh Windows x64 processes on a Core i5-13600KF after token scoring finished. Each process makes one continuous call. All output digests matched. No speedup or latency guarantee follows from these observations. Go heap object bytes are sampled every 16 MiB of input. Peaks between samples, other memory classes and operating system RSS are outside the measurement.

## Try a large file locally

For an existing append-only file, preserve the original. To inspect a snapshot, send the result to a new path. To follow later additions, choose a fresh session name. Use a separate private location for state. The first session call reads the existing history. Advance the session only when the consumer can accept the full delivery. Run these Bash commands in a private directory with new destination paths and enough storage. Use either the first command for a snapshot or the last two commands for polling.

```sh
./tlog.exe service.log -o service.view
./tlog.exe service.log --session orders --new > initial.view
./tlog.exe service.log --session orders --new --json > updates.view
```

For a new deployment start with a representative sample and check rare errors using `show`. A single line including its delimiter must fit within 1 MiB for the readable view. The full file can be much larger. The view is not redacted. Keep it private and never send it to a model without reviewing the content and the model's available context.

## Reproduce from source

Keep all three archives in a private directory named by DATA_DIR. Use the filenames above. About 421 MB of compressed input is read locally. No extraction to disk is required. Use a fresh scratch directory. Lower the worker count if memory is constrained. The number of workers affects wall time, not request boundaries. Compare fingerprints and deterministic counts before updating the reports.

```sh
go build -trimpath -buildvcs=false -ldflags "-s -w" -o tlog.exe ./cmd/tlog
python -m pip install tiktoken==0.14.0 numpy==2.5.3
python -c "from pathlib import Path; Path('.cache').mkdir(exist_ok=True)"
python benchmarks/tools/scale.py ./tlog.exe --local DATA_DIR --workers 8 --output .cache/scale.json
go build -trimpath -o .cache/stream.exe ./benchmarks/stream
python benchmarks/tools/scale.py .cache/stream.exe --continuous --local DATA_DIR --output .cache/continuous.json
python benchmarks/report.py --check
```

Use Python 3.14 for the recorded package versions. The scoring program records completed families as it runs. Only a report containing all three is accepted. The final check verifies the committed figures offline. Regenerate them with `python benchmarks/report.py` only after reviewing the new results. '-test.bench=BenchmarkEngine/(auto|rows|raw)$|BenchmarkField

We verified the SHA-256 of every original archive before reading members. See [the recorded pins and counts](../data/scale.json) and the [catalog](corpora.md) for authors and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) data terms. No individual external log entries are distributed.

- [Elasticsearch server logs](https://zenodo.org/records/10516227) contribute the entire `elasticsearch/elasticsearch.log` member of `elasticsearch.tar.gz`. It dominates total volume.
- [RCAEval v2](https://zenodo.org/records/14590730) contributes all 30 `/logs.csv` members of `RE3-SS.zip`, including headers. Other RCAEval archives, labels and metrics are excluded.
- [ABRLog](https://zenodo.org/records/21892365) contributes every `.txt` member of `ABRLog_Dataset.zip`, including small reports.

ZIP members are read in lexical path order. Collection hashes cover concatenated source bytes in that order. No files are merged for scoring. Every input byte is retained, including repeated messages, blank lines and unterminated tails. A line is a physical line, not necessarily a complete logical event. There is no deduplication. The [78-window study](field.md) overlaps this data and must not be added to it.

## How to read the numbers

Each request contains the longest prefix ending in LF within 2 MiB, or the entire remaining tail below that limit. A fresh dev.5 CLI receives those original bytes on stdin with automatic byte selection. Each request starts at line 1. A production agent needs the source and request offset for global citations. The encoder still uses bounded internal blocks. The reference counts the **complete original and delivered text for the same request** with tiktoken 0.14.0 and special tokens disabled. The 1 MiB limit of `stats` does not apply to this external measurement.

Weighted savings divide total tokens saved by total source tokens. Medians give each request equal weight, even a tiny final tail. Negative savings mean growth. Escaping unsafe text and using bytes for candidate selection can increase token cost. The results do not include chat wrappers, tool metadata, follow-up retrieval, model processing or response quality. The 2 MiB cap is a benchmark parameter, not a suggested model context size.

The [continuous test](../stream/main.go) runs `tlog.View` once with default options and hashes the output. It covers the same Elasticsearch bytes, preserves line numbering across blocks and does not tokenize. Its output size may differ from the sum of separately rendered requests. The [local measurement](../data/continuous.json) includes gzip inflation, input and output hashing, parsing and rendering. Archive verification and program startup occur before timing. The destination is a hash writer. The report uses three fresh Windows x64 processes on a Core i5-13600KF after token scoring finished. Each process makes one continuous call. All output digests matched. No speedup or latency guarantee follows from these observations. Go heap object bytes are sampled every 16 MiB of input. Peaks between samples, other memory classes and operating system RSS are outside the measurement.

## Try a large file locally

For an existing append-only file, preserve the original. To inspect a snapshot, send the result to a new path. To follow later additions, choose a fresh session name. Use a separate private location for state. The first session call reads the existing history. Advance the session only when the consumer can accept the full delivery. Run these Bash commands in a private directory with new destination paths and enough storage. Use either the first command for a snapshot or the last two commands for polling.

```sh
./tlog.exe service.log -o service.view
./tlog.exe service.log --session orders --new > initial.view
./tlog.exe service.log --session orders --new --json > updates.view
```

For a new deployment start with a representative sample and check rare errors using `show`. A single line including its delimiter must fit within 1 MiB for the readable view. The full file can be much larger. The view is not redacted. Keep it private and never send it to a model without reviewing the content and the model's available context.

## Reproduce from source

Keep all three archives in a private directory named by DATA_DIR. Use the filenames above. About 421 MB of compressed input is read locally. No extraction to disk is required. Use a fresh scratch directory. Lower the worker count if memory is constrained. The number of workers affects wall time, not request boundaries. Compare fingerprints and deterministic counts before updating the reports.

```sh
go build -trimpath -buildvcs=false -ldflags "-s -w" -o tlog.exe ./cmd/tlog
python -m pip install tiktoken==0.14.0 numpy==2.5.3
python -c "from pathlib import Path; Path('.cache').mkdir(exist_ok=True)"
python benchmarks/tools/scale.py ./tlog.exe --local DATA_DIR --workers 8 --output .cache/scale.json
go build -trimpath -o .cache/stream.exe ./benchmarks/stream
python benchmarks/tools/scale.py .cache/stream.exe --continuous --local DATA_DIR --output .cache/continuous.json
python benchmarks/report.py --check
```

Use Python 3.14 for the recorded package versions. The scoring program records completed families as it runs. Only a report containing all three is accepted. The final check verifies the committed figures offline. Regenerate them with `python benchmarks/report.py` only after reviewing the new results. '-test.benchmem' '-test.benchtime=300ms' '-test.count=1'
```

The library reuses storage within each call, validates JSON with Go's standard library and retains the original lexemes. ASCII scanning skips eight printable bytes at a time and falls back to the Unicode and control checks. The CLI uses tiktoken-go/tokenizer and regexp2 for exact token selection. The default path does not run a tokenizer. Archive compression is independent of readable views.

## Which bytes were counted?

We verified the SHA-256 of every original archive before reading members. See [the recorded pins and counts](../data/scale.json) and the [catalog](corpora.md) for authors and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) data terms. No individual external log entries are distributed.

- [Elasticsearch server logs](https://zenodo.org/records/10516227) contribute the entire `elasticsearch/elasticsearch.log` member of `elasticsearch.tar.gz`. It dominates total volume.
- [RCAEval v2](https://zenodo.org/records/14590730) contributes all 30 `/logs.csv` members of `RE3-SS.zip`, including headers. Other RCAEval archives, labels and metrics are excluded.
- [ABRLog](https://zenodo.org/records/21892365) contributes every `.txt` member of `ABRLog_Dataset.zip`, including small reports.

ZIP members are read in lexical path order. Collection hashes cover concatenated source bytes in that order. No files are merged for scoring. Every input byte is retained, including repeated messages, blank lines and unterminated tails. A line is a physical line, not necessarily a complete logical event. There is no deduplication. The [78-window study](field.md) overlaps this data and must not be added to it.

## How to read the numbers

Each request contains the longest prefix ending in LF within 2 MiB, or the entire remaining tail below that limit. A fresh dev.5 CLI receives those original bytes on stdin with automatic byte selection. Each request starts at line 1. A production agent needs the source and request offset for global citations. The encoder still uses bounded internal blocks. The reference counts the **complete original and delivered text for the same request** with tiktoken 0.14.0 and special tokens disabled. The 1 MiB limit of `stats` does not apply to this external measurement.

Weighted savings divide total tokens saved by total source tokens. Medians give each request equal weight, even a tiny final tail. Negative savings mean growth. Escaping unsafe text and using bytes for candidate selection can increase token cost. The results do not include chat wrappers, tool metadata, follow-up retrieval, model processing or response quality. The 2 MiB cap is a benchmark parameter, not a suggested model context size.

The [continuous test](../stream/main.go) runs `tlog.View` once with default options and hashes the output. It covers the same Elasticsearch bytes, preserves line numbering across blocks and does not tokenize. Its output size may differ from the sum of separately rendered requests. The [local measurement](../data/continuous.json) includes gzip inflation, input and output hashing, parsing and rendering. Archive verification and program startup occur before timing. The destination is a hash writer. The report uses three fresh Windows x64 processes on a Core i5-13600KF after token scoring finished. Each process makes one continuous call. All output digests matched. No speedup or latency guarantee follows from these observations. Go heap object bytes are sampled every 16 MiB of input. Peaks between samples, other memory classes and operating system RSS are outside the measurement.

## Try a large file locally

For an existing append-only file, preserve the original. To inspect a snapshot, send the result to a new path. To follow later additions, choose a fresh session name. Use a separate private location for state. The first session call reads the existing history. Advance the session only when the consumer can accept the full delivery. Run these Bash commands in a private directory with new destination paths and enough storage. Use either the first command for a snapshot or the last two commands for polling.

```sh
./tlog.exe service.log -o service.view
./tlog.exe service.log --session orders --new > initial.view
./tlog.exe service.log --session orders --new --json > updates.view
```

For a new deployment start with a representative sample and check rare errors using `show`. A single line including its delimiter must fit within 1 MiB for the readable view. The full file can be much larger. The view is not redacted. Keep it private and never send it to a model without reviewing the content and the model's available context.

## Reproduce from source

Keep all three archives in a private directory named by DATA_DIR. Use the filenames above. About 421 MB of compressed input is read locally. No extraction to disk is required. Use a fresh scratch directory. Lower the worker count if memory is constrained. The number of workers affects wall time, not request boundaries. Compare fingerprints and deterministic counts before updating the reports.

```sh
go build -trimpath -buildvcs=false -ldflags "-s -w" -o tlog.exe ./cmd/tlog
python -m pip install tiktoken==0.14.0 numpy==2.5.3
python -c "from pathlib import Path; Path('.cache').mkdir(exist_ok=True)"
python benchmarks/tools/scale.py ./tlog.exe --local DATA_DIR --workers 8 --output .cache/scale.json
go build -trimpath -o .cache/stream.exe ./benchmarks/stream
python benchmarks/tools/scale.py .cache/stream.exe --continuous --local DATA_DIR --output .cache/continuous.json
python benchmarks/report.py --check
```

Use Python 3.14 for the recorded package versions. The scoring program records completed families as it runs. Only a report containing all three is accepted. The final check verifies the committed figures offline. Regenerate them with `python benchmarks/report.py` only after reviewing the new results.
