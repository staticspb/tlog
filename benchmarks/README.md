# Benchmark guide

Choose the question first. Each suite uses a different workload. Counts from different rows below cannot be added into a single savings rate.

| Question | Test | Inputs and baseline | Evidence in source |
|---|---|---|---|
| Should a Go app log directly? | [Go logging](../docs/logging.md) | Five deterministic workloads. JSON, staged conversion and direct delivery with the same events. Prior handler at e170403. | [Trials](data/pipeline.json) |
| Do real logs compress? | [Public replay](guides/field.md) | 78 bounded windows across three families. Exact and byte selection. Four polls per window. | [Window counts](data/field.json) |
| Where can output grow? | [CLI regression](guides/cli.md) | 50 inputs including 42 CI projects and overlapping AWS representations. | [Per-input counts](data/results.json) |
| Does an append reread the history? | [File sessions](guides/cli.md) | 30 trials per condition on 1 to 1,024 MiB histories. | [Read volume and latency](data/stream.json) |
| Is the evidence still usable? | [Inspection lab](../examples/README.md) | 16 local fixtures with known source lines. The [optional evaluator](evaluation/README.md) is a separate experiment. | [Checks](tools/replay.py) |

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

- `tools/` contains measurement programs, replay checks and renderers. `report.py` is the common report entry point.
- `data/` contains reviewed measurements only. Keep scratch output in `.cache/` and public archives outside the repository.
- `baselines/` holds the optional Node comparison adapter and pinned packages.
- `experiments/` holds the source verifier and synthetic [identifier study](../docs/research.md). `evaluation/` holds the independent diagnostic harness.
