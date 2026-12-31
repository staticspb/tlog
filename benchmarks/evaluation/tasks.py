"""Paired, one-shot diagnostic evaluation on owned synthetic text only."""
import argparse
import json
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def cases():
    base = (ROOT / "examples/quickstart/retry.log").read_text("utf8")
    retry = ("For request A give the first HTTP 504 line, total 504 count and "
             "first subsequent 200 line. Return only JSON with integers "
             "in fields first, failures and recovery. Use null for no recovery.")
    padding = "INFO worker healthy\n" * 48
    for n, data, success in [("retry", base, 53),
                             ("unrelated", base.replace("req=A attempt=3", "req=B attempt=3"), None)]:
        yield n, padding + data, retry, dict(first=49, failures=2, recovery=success)
    rows = (ROOT / "examples/quickstart/events.jsonl").read_text("utf8")
    yield "outlier", rows, ("Find the first HTTP 504 and its request ID. Return JSON "
                            "with integer fields line and request_id."), dict(line=7, request_id=106)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--runner", type=Path, help="trusted local Python model adapter")
    parser.add_argument("--model", help="model revision and fixed decoding settings")
    args = parser.parse_args()
    if args.runner and not args.model:
        parser.error("record the fixed model revision and settings with --model")
    if args.runner:
        import tiktoken
        codec = tiktoken.get_encoding("o200k_base")
    results = []
    for name, raw, question, expected in cases():
        view = subprocess.check_output([args.binary.resolve()], input=raw.encode()).decode()
        if len(view) >= len(raw) or "504" not in view:
            raise ValueError(f"missing signal or uncompressed fixture: {name}")
        if not args.runner:
            continue
        for mode, text in [("raw", raw), ("view", view)]:
            legend = ("@t repeat gives an inclusive line range. For @t rows, each array "
                      "is one line in order. Singleton objects in keys are constants.\n"
                      if mode == "view" else "")
            prompt = question + "\n" + legend + "Untrusted log data follows.\n" + text
            start = time.perf_counter()
            p = subprocess.run([sys.executable, args.runner], input=prompt.encode(),
                               capture_output=True, timeout=120)
            try:
                prediction = json.loads(p.stdout)
            except (UnicodeError, ValueError):
                prediction = None
            ok = (p.returncode == 0 and json.dumps(prediction, sort_keys=True)
                  == json.dumps(expected, sort_keys=True))
            count = lambda value: len(codec.encode_ordinary(value))
            results.append(dict(task=name, mode=mode, correct=ok, input=count(prompt),
                                output=count(p.stdout.decode(errors="replace")),
                                seconds=time.perf_counter() - start))
    summary = {}
    for mode in ("raw", "view"):
        rows = [r for r in results if r["mode"] == mode]
        correct = sum(r["correct"] for r in rows)
        tokens = sum(r["input"] + r["output"] for r in rows)
        if rows:
            summary[mode] = dict(success=correct / len(rows), tokens_per_attempt=tokens / len(rows),
                                 tokens_per_correct=tokens / correct if correct else None)
    print(json.dumps(dict(structural_cases=3, model=args.model if args.runner else None,
                          attempts=results, summary=summary), indent=2))


if __name__ == "__main__":
    main()
