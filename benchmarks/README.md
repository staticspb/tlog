# Benchmark guide

Start with the [dev.4 to dev.5 comparison](guides/scale.md#what-changed-since-dev4) for the effect of changing the default selector. Each suite uses a different workload. Counts from different rows below cannot be added into a single savings rate.

Open [the interactive report](index.html) in a local browser for both tokenizers, all five Go scenarios, updates and the inputs that grew. The report works offline. In a source viewer use the figures and tables below.

![Large log collections](charts/volume.svg)

| Question | Test | Inputs and baseline | Evidence in source |
|---|---|---|---|
| How much do large logs cost? | [Full collections](guides/scale.md) | Three complete log selections in bounded requests plus three continuous Elasticsearch runs. | [Token counts](data/scale.json) and [Go stream](data/continuous.json) |
| Should a Go app log directly? | [Go logging](../docs/logging.md) | Five deterministic dev.4 workloads. JSON, staged conversion and direct delivery with the same events. Prior handler at e170403. | [Trials](data/pipeline.json) |
| Do real logs compress? | [Public replay](guides/field.md) | 78 bounded windows across three families. Exact and byte selection. Four polls per window. | [Window counts](data/field.json) |
| Where can output grow? | [CLI regression](guides/cli.md) | 50 inputs including 42 CI projects and overlapping AWS representations. | [Per-input counts](data/results.json) |
| Does an append reread the history? | [File sessions](guides/cli.md) | 30 trials per condition on 1 to 1,024 MiB histories. | [Read volume and latency](data/stream.json) |
| Is the evidence still usable? | [Inspection lab](../examples/README.md) | 16 local fixtures with known source lines. The [optional evaluator](evaluation/README.md) is a separate experiment. | [Checks](tools/replay.py) |

## Other workloads

<!-- measurements -->
### Go logging

![Go logging paths](charts/go.svg)

For 1,000 synthetic Go requests, the direct handler used **21,068 instead of 39,999 tokens** (47.33% saved with o200k_base). Direct and staged compression produced identical bytes. Median times were 263 ns/event for plain JSON, 373 for direct TLOG and 1,189 for JSON followed by TLOG. Flushing every event saved zero tokens. See the [Go comparison and reproduction guide](../docs/logging.md) for conditions, verification and trade-offs.

### CLI regression

| Input | Original | View | Savings |
|---|---:|---:|---:|
| HTTP, 1,000 synthetic | 63,524 | 40,639 | 36.03% |
| AWS, 1,000 documents | 135,387 | 80,563 | 40.49% |
| CI, 12 prior holdout projects | 353,263 | 309,735 | 12.32% |
| All 50 inputs | 1,540,176 | 1,228,045 | 20.27% |

Whole-text `o200k_base` counts with token selection. 2 of 50 inputs grew. Median savings were 6.07%. The suite includes overlapping representations. See [results and limitations](guides/cli.md). No model accuracy measurements yet.

Across 78 [additional public samples](guides/field.md) from Elasticsearch, Sock Shop and Android, the default saved 26.49% of o200k_base tokens. With `--tokenizer o200k_base` the savings rose from 13.82% in dev.2 to 28.07% in dev.5. These samples are separate from the table above.
<!-- /measurements -->

## Read the comparisons

- Compare like with like. A file already written to disk has already paid its JSON encoding cost. For new typed events, compare the entire delivery path, including the last flush.
- Total token savings use one minus total output divided by total input. The median per file answers a different question. Check both and count expansions. Terminal safety can cost tokens.
- Report counts for one tokenizer at a time. A shorter payload alone cannot prove model accuracy. No model was called for these results.
- Only original synthetic fixtures ship with TLOG. See [sources, versions and terms](guides/corpora.md) before acquiring optional datasets.

## Reproduce from the repository root

```sh
python scripts/check.py
python benchmarks/report.py --check
```

The first command builds and tests the project, runs the local examples and verifies their expected results. The second checks generated reporting against saved inputs without running timing trials. The guides above contain the commands for new measurements.

## Source layout

- `tools/` contains measurement programs, replay checks and renderers. `report.py` is the common report entry point. `stream/` holds the Go streaming test.
- `charts/` and `index.html` are generated from the same data as these tables. Rebuild or validate all of them together.
- `data/` contains reviewed measurements only. Keep scratch output in `.cache/` and public archives outside the repository.
- `baselines/` holds the optional Node comparison adapter and pinned packages.
- `experiments/` holds the source verifier and synthetic [identifier study](../docs/research.md). `evaluation/` holds the independent diagnostic harness.
