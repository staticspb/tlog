# Large logs

[All comparisons](../README.md) · [Offline explorer](../index.html) · [Source credits](corpora.md)

The primary measurement asks how many tokens an agent would receive if it inspected every selected line through bounded requests. The continuous test asks whether the public Go library can read one large file without requiring application-level splitting. They have different boundaries and different units.

![Token usage on the complete log selections](../charts/volume.svg)

<!-- measurements -->
| Collection | Files | Physical lines | Source bytes | View bytes | Requests |
|---|---:|---:|---:|---:|---:|
| Elasticsearch | 1 | 14,001,234 | 8,565,304,619 | 6,952,726,886 | 4,088 |
| Android | 1,012 | 9,971,165 | 1,221,599,973 | 1,037,786,485 | 1,427 |
| Sock Shop | 30 | 2,592,696 | 680,133,880 | 455,244,880 | 338 |
| Combined | 1,043 | 26,565,095 | 10,467,038,472 | 8,445,758,251 | 5,853 |

### o200k_base

| Collection | Original | View | Tokens saved | Weighted savings | Median per request | Worst | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 2,645,640,764 | 2,322,690,579 | 322,950,185 | 12.21% | 12.06% | 6.00% | 0 |
| Android | 474,956,568 | 406,140,921 | 68,815,647 | 14.49% | 6.28% | -3.52% | 34 |
| Sock Shop | 258,120,255 | 191,417,740 | 66,702,515 | 25.84% | 25.54% | 15.36% | 0 |
| Combined | 3,378,717,587 | 2,920,249,240 | 458,468,347 | 13.57% | – | – | 34 |

### cl100k_base

| Collection | Original | View | Tokens saved | Weighted savings | Median per request | Worst | Grew |
|---|---:|---:|---:|---:|---:|---:|---:|
| Elasticsearch | 2,665,335,845 | 2,335,172,213 | 330,163,632 | 12.39% | 12.26% | 6.02% | 0 |
| Android | 474,349,463 | 405,816,063 | 68,533,400 | 14.45% | 6.29% | -3.37% | 35 |
| Sock Shop | 258,138,062 | 190,886,260 | 67,251,802 | 26.05% | 25.80% | 15.61% | 0 |
| Combined | 3,397,823,370 | 2,931,874,536 | 465,948,834 | 13.71% | – | – | 35 |

### One continuous Go call

Elasticsearch covered 14,001,234 lines in one call. Output fell from 8,565,304,619 to 6,996,936,303 bytes (18.31% saved). The median of three runs was 38.49 seconds (212.2 MiB/s). The highest of 1,530 samples of Go heap objects was 3.46 MiB. The source digest and line count match the independent CLI replay.
<!-- /measurements -->

## Which bytes were counted?

We verified the SHA-256 of every original archive before reading members. See [the recorded pins and counts](../data/scale.json) and the [catalog](corpora.md) for authors and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) data terms. No individual external log entries are distributed.

- [Elasticsearch server logs](https://zenodo.org/records/10516227) contribute the entire `elasticsearch/elasticsearch.log` member of `elasticsearch.tar.gz`. It dominates total volume.
- [RCAEval v2](https://zenodo.org/records/14590730) contributes all 30 `/logs.csv` members of `RE3-SS.zip`, including headers. Other RCAEval archives, labels and metrics are excluded.
- [ABRLog](https://zenodo.org/records/21892365) contributes every `.txt` member of `ABRLog_Dataset.zip`, including small reports.

ZIP members are read in lexical path order. Collection hashes cover concatenated source bytes in that order. No files are merged for scoring. Every input byte is retained, including repeated messages, blank lines and unterminated tails. A line is a physical line, not necessarily a complete logical event. There is no deduplication. The [78-window study](field.md) overlaps this data and must not be added to it.

## How to read the numbers

Each request contains the longest prefix ending in LF within 2 MiB, or the entire remaining tail below that limit. A fresh dev.4 CLI receives those original bytes on stdin with automatic byte selection. Each request starts at line 1. A production agent needs the source and request offset for global citations. The encoder still uses bounded internal blocks. The reference counts the **complete original and delivered text for the same request** with tiktoken 0.14.0 and special tokens disabled. The 1 MiB limit of `stats` does not apply to this external measurement.

Weighted savings divide total tokens saved by total source tokens. Medians give each request equal weight, even a tiny final tail. Negative savings mean growth. Escaping unsafe text and using bytes for candidate selection can increase token cost. The results do not include chat wrappers, tool metadata, follow-up retrieval, model processing or response quality. The 2 MiB cap is a benchmark parameter, not a suggested model context size.

The [continuous test](../stream/main.go) runs `tlog.View` once with default options and hashes the output. It covers the same Elasticsearch bytes, preserves line numbering across blocks and does not tokenize. Its output size may differ from the sum of separately rendered requests. The [local measurement](../data/continuous.json) includes gzip inflation, input and output hashing, parsing and rendering. Archive verification and program startup occur before timing. The destination is a hash writer. The report uses three fresh Windows x64 processes on a Core i5-13600KF after token scoring finished. Each process makes one continuous call. An exploratory run during scoring took 58.12 seconds and is excluded from the three-trial median. All output digests matched. No speedup or latency guarantee follows from these observations. Go heap object bytes are sampled every 16 MiB of input. Peaks between samples, other memory classes and operating system RSS are outside the measurement.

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
