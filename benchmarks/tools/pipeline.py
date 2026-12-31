"""Measure equivalent slog deliveries locally. All examples are synthetic."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

CASES = {"single": 1, "short": 10, "orders": 1000, "nested": 128, "immediate": 1000}
PATHS = ("json", "staged", "direct", "previous")
ENCODINGS = ("o200k_base", "cl100k_base")
HERE = Path(__file__).resolve().parent
SOURCE = HERE.parents[1] / "examples/compare/main.go"
# Count completed batches, normalized by events. The staged immediate
# path allocates a fresh parser per event and is checked for content only.
REPEATS = {
    "single": (150000, 1600, 80000, 80000),
    "short": (16000, 1600, 10000, 10000),
    "orders": (160, 40, 120, 120),
    "nested": (800, 200, 320, 100),
    "immediate": (160, 0, 160, 160),
}


def fingerprint(data):
    return hashlib.sha256(data).hexdigest()


def decode(data):
    """Independent, strict reader for just the JSON and row forms used here."""
    lines = iter(data.decode("utf8").splitlines())
    result = []
    for line in lines:
        if not line.startswith("@t "):
            result.append(json.loads(line))
            continue
        match = re.fullmatch(r"@t rows L(\d+)-(\d+) keys (?:\(objects fixed\) )?(\[.*\])", line)
        if not match or int(match[1]) != len(result) + 1 or int(match[2]) < int(match[1]):
            raise ValueError("unexpected view or invalid span")
        keys = json.loads(match[3])
        for _ in range(int(match[1]), int(match[2]) + 1):
            values = iter(json.loads(next(lines)))
            event = {}
            for key in keys:
                if isinstance(key, str):
                    event[key] = next(values)
                elif isinstance(key, dict) and len(key) == 1:
                    event.update(key)
                else:
                    raise ValueError("bad key")
            if list(values) or len(event) != len(keys):
                raise ValueError("unexpected schema")
            result.append(event)
    return result


def invoke(exe, name, mode, batches=0):
    path = "direct" if mode == "previous" else mode
    return subprocess.check_output([exe, "-case", name, "-path", path, "-measure", str(batches)],
                                   timeout=60)


def expected(name, n):
    result = []
    for i in range(1, n + 1):
        timestamp = f"2026-01-01T12:00:{i // 1000:02}.{i % 1000:03}".rstrip("0").rstrip(".") + "Z"
        status = 504 if i % 100 == 7 else 200
        event = dict(time=timestamp, level="INFO", msg="response", service="orders",
                     request_id=i, status=status)
        if name == "nested":
            event["peer"] = dict(region="東京", route='/carts/"active"', retry=status == 504)
        result.append(event)
    return result


def verify(exe, previous=None):
    samples = {}
    for name, n in CASES.items():
        answers = expected(name, n)
        forms = {}
        for path in PATHS if previous else PATHS[:3]:
            raw = invoke(previous if path == "previous" else exe, name, path)
            if json.dumps(decode(raw)) != json.dumps(answers):
                raise ValueError(f"event drift in {name}/{path}")
            forms[path] = raw
        if forms["direct"] != forms["staged"]:
            raise ValueError(f"different rendered payloads in {name}")
        samples[name] = forms
    return samples


def measure(current, previous):
    import tiktoken
    data = verify(current, previous)
    encoders = {k: tiktoken.get_encoding(k) for k in ENCODINGS}
    report = dict(schema=1, previous="e170403", harness=fingerprint(SOURCE.read_bytes()),
                  reference=tiktoken.__version__, cases={})
    hosts = set()
    for name, forms in data.items():
        group = report["cases"][name] = {}
        for path, raw in forms.items():
            counts = {k: len(codec.encode_ordinary(raw.decode())) for k, codec in encoders.items()}
            group[path] = dict(bytes=len(raw), sha256=fingerprint(raw), tokens=counts, trials=[])
        active = [p for p, n in zip(PATHS, REPEATS[name]) if n]
        for i in range(12):
            # Balance position over complete rotations. Reverse every cycle.
            order = active[::-1] if i // len(active) % 2 else active
            offset = i % len(active)
            for path in order[offset:] + order[:offset]:
                reps = REPEATS[name][PATHS.index(path)]
                binary = previous if path == "previous" else current
                result = json.loads(invoke(binary, name, path, reps))
                hosts.add((result.pop("go"), result.pop("target")))
                if result["events"] != CASES[name] * reps or result["ns"] <= 0:
                    raise ValueError("invalid timed run")
                group[path]["trials"].append(result)
        print("Measured", name, flush=True)
    if len(hosts) != 1:
        raise ValueError("toolchain or platform mismatch")
    report["go"], report["target"] = hosts.pop()
    return report


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("current", type=Path)
    parser.add_argument("--previous", type=Path)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--cli", type=Path, help="verify offline token counts with this TLOG CLI")
    args = parser.parse_args()
    if args.previous and args.output:
        report = measure(args.current.resolve(), args.previous.resolve())
        args.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf8", newline="\n")
    elif args.previous or args.output:
        parser.error("use --previous and --output together")
    else:
        samples = verify(args.current.resolve())
        guide = (HERE.parents[1] / "docs/logging.md").read_text(encoding="utf8")
        if (samples["short"]["direct"].decode() not in guide
                or samples["short"]["json"].decode().splitlines()[6] not in guide):
            raise ValueError("stale example in logging guide")
        saved = json.loads((HERE.parent / "data/pipeline.json").read_text(encoding="utf8"))
        for name, forms in samples.items():
            for path, raw in forms.items():
                row = saved["cases"][name][path]
                if (len(raw), fingerprint(raw)) != (row["bytes"], row["sha256"]):
                    raise ValueError(f"stale payload for {name}/{path}")
            if args.cli:
                for enc in ENCODINGS:
                    cmd = [args.cli.resolve(), "stats", "--tokenizer", enc, "--json",
                           "--batch-lines", "1" if name == "immediate" else "1024"]
                    stats = json.loads(subprocess.check_output(cmd, input=forms["json"], timeout=60))
                    pair = [saved["cases"][name][p]["tokens"][enc] for p in ("json", "direct")]
                    if pair != [stats["input_tokens"], stats["output_tokens"]]:
                        raise ValueError(f"token count mismatch in {name}/{enc}")
        print("Five equivalent slog workloads verified, including every request and status.")
