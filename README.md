# TLOG

A local tool in development for giving AI agents shorter logs while keeping the original evidence easy to check.

**Research stage.** The repository contains a design brief and a reproducible tokenizer experiment. The Go library and command-line tool are planned. TLOG is a working name.

## What the first release should do

A test run contains thousands of successful requests and ten timeouts. An agent needs to find the first timeout, check whether that request recovered and point to the original lines. The tool should preserve those details while removing repeated structure.

- **Read existing logs** from files or a pipe, with a readable view and source references.
- **Restore original bytes** from a separate self-contained archive.
- **Write events directly** through Go's structured logging interface, without an intermediate text log.

## Try the research experiment

In an isolated Python 3.10+ environment, run these commands from the project root. The first run may download the tokenizer vocabularies. The experiment generates all log records locally.

```sh
python -m pip install tiktoken==0.14.0
python experiments/http_ids/probe.py
```

Compare the output with the [recorded counts](experiments/http_ids/results.json). The probe compares raw JSON Lines with a shared template, an inline identifier table and an external mapping. It checks reconstruction on a fixed synthetic schema. It does not measure real-world compression, speed or model accuracy.

## Continue the work

- [Implementation brief](docs/build-prompt.md) covers scope, design decisions, delivery stages and acceptance tests.
- [Research notes](docs/research.md) explain the evidence, trade-offs and limitations.
- [Contributor and agent instructions](AGENTS.md) describe the current checks and documentation rules.

The intended license is MIT. See the [implementation brief](docs/build-prompt.md) for release requirements.
