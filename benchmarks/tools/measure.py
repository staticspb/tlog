"""Reproducible CLI comparison. Keep the input and tool output out of the report."""
import argparse
import csv
import hashlib
import io
import json
import platform
import statistics
import subprocess
import sys
import zipfile
from pathlib import Path

import tiktoken

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "benchmarks/experiments"))
from corpus.check import load
from http_ids.probe import case

ENCODINGS = ("o200k_base", "cl100k_base")


def digest(p):
    return hashlib.sha256(p).hexdigest()


def inputs(folder):
    for n in (1000, 3000):
        yield f"http-{n}", case(n, 1000)["jsonl"].encode()
    yield "tiny", b"OK\n"
    yield "heartbeat", b"INFO heartbeat worker=orders\n" * 500 + b"ERROR status=504\n"
    yield "entropy", b"".join(hashlib.sha256(str(i).encode()).hexdigest().encode()
                             + b"\n" for i in range(500))
    yield "mixed", (b"build\nTest #1\n  at main:12\n" * 80 + "中文\n".encode()
                    + b"FAIL module=x\nTraceback\n  at worker:44\n")
    if folder:
        bulk = load("aws-10k.txt", folder).split(b"\n", 14)[14].splitlines(keepends=True)
        yield "aws-documents", b"".join(bulk[1:2000:2])
        yield "aws-bulk", b"".join(bulk[:2000])
        with zipfile.ZipFile(io.BytesIO(load("LogChunks.zip", folder))) as z:
            paths = sorted((p for p in z.namelist()
                            if p.startswith("LogChunks/logs/") and p.endswith(".log")),
                           key=lambda p: digest(p.encode()))
            used = set()
            for p in paths:
                project = p.split("/")[3]
                if project in used or not 1024 <= z.getinfo(p).file_size <= 131072:
                    continue
                data = z.read(p)
                try:
                    data.decode("utf8")
                except UnicodeDecodeError:
                    continue
                used.add(project)
                yield f"ci-{len(used):02}", data
                if len(used) == 42:
                    break
            if len(used) != 42:
                raise ValueError("missing projects in the pinned corpus")


def compare(data, node_dir):
    src = (ROOT / "benchmarks/baselines/compare.mjs").read_text("utf8")
    command = ["node", "--input-type=module", "--eval", src]
    outputs = json.loads(subprocess.check_output(command, input=data, cwd=node_dir))
    rows = [json.loads(line) for line in data.splitlines()]
    stream = io.StringIO()
    writer = csv.DictWriter(stream, fieldnames=list(rows[0]), lineterminator="\n")
    writer.writeheader()
    writer.writerows(rows)
    outputs["csv"] = stream.getvalue()
    return {key: value.encode("utf8") for key, value in outputs.items()}


def verify_http(text, data):
    """Independent structural check for the generated HTTP rows."""
    records = []
    lines = iter(text.splitlines())
    for line in lines:
        if line.startswith(b"@t rows "):
            header, spec = line.split(b" [", 1)
            schema = json.loads(b"[" + spec)
            start, end = map(int, header.split()[2][1:].split(b"-"))
            if start != len(records) + 1:
                raise ValueError("broken source span")
            for _ in range(start, end + 1):
                fields = iter(json.loads(next(lines)))
                event = {}
                for col in schema:
                    if isinstance(col, dict):
                        event.update(col)
                    else:
                        event[col] = next(fields)
                if list(fields):
                    raise ValueError("extra fields")
                records.append(event)
        else:
            records.append(json.loads(line))
    if records != [json.loads(line) for line in data.splitlines()]:
        raise ValueError("changed event data")
    return [i for i, event in enumerate(records, 1) if event["status"] == 504]


def run(args):
    codecs = {n: tiktoken.get_encoding(n) for n in ENCODINGS}
    results = []
    exe = str(args.binary.resolve())

    def call(data, *flags):
        return subprocess.check_output([exe, *flags], input=data, timeout=120)

    for name, data in inputs(args.local):
        packed = call(data, "pack")
        if call(packed, "unpack") != data:
            raise ValueError("archive mismatch")
        forms = {"input": data}
        for method in ("raw", "runs", "rows", "ansi", "auto"):
            forms[method] = call(data, "--strategy", method)
        if args.node and name.startswith("http-"):
            forms.update(compare(data, args.node))
        row = dict(dataset=name, bytes=len(data), sha256=digest(data),
                   archive_bytes=len(packed), tokens={})
        for enc, codec in codecs.items():
            selected = call(data, "--tokenizer", enc)
            if name.startswith("http-"):
                row.setdefault("locations_504", {})[enc] = verify_http(selected, data)
                if args.node:
                    row["summary_has_literal_504"] = b"504" in forms["logpare_summary"]
            if name.startswith("ci-"):
                i = int(name[3:])
                row["split"] = "development" if i <= 12 else "validation" if i <= 30 else "holdout"
            candidates = dict(forms, selected=selected)
            if args.previous:
                candidates["previous"] = subprocess.check_output(
                    [args.previous.resolve(), "--tokenizer", enc], input=data, timeout=120)
            counts = {k: len(codec.encode_ordinary(v.decode("utf8")))
                      for k, v in candidates.items()}
            stats = json.loads(call(data, "stats", "--json", "--tokenizer", enc))
            if (stats["input_tokens"], stats["output_tokens"]) != (counts["input"], counts["selected"]):
                raise ValueError(f"token parity failed for {name} on {enc}")
            row["tokens"][enc] = counts
        results.append(row)

    aggregate = {}
    for enc in ENCODINGS:
        values = [row["tokens"][enc] for row in results]
        savings = [100 * (1 - v["selected"] / v["input"]) for v in values]
        aggregate[enc] = dict(samples=len(values), mean=statistics.mean(savings),
                              median=statistics.median(savings), worst=min(savings),
                              best=max(savings), expanded=sum(x < 0 for x in savings),
                              weighted=100 * (1 - sum(v["selected"] for v in values)
                                              / sum(v["input"] for v in values)))
    return {"schema": 2, "reference": tiktoken.__version__, "python": platform.python_version(),
            "previous_sha256": digest(args.previous.read_bytes()) if args.previous else None,
            "comparisons": bool(args.node), "results": results, "aggregate": aggregate}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--local", type=Path, help="directory of verified corpus files")
    parser.add_argument("--previous", type=Path, help="previous CLI for paired token measurements")
    parser.add_argument("--node", type=Path, help="directory with the optional npm baselines")
    parser.add_argument("--output", type=Path, required=True)
    options = parser.parse_args()
    report = run(options)
    options.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf8")
    print(json.dumps(report["aggregate"], indent=2))
