"""Measure cumulative input token counts at comparable source volumes."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import subprocess

if __package__:
    from .scale import SOURCES, LIMIT, FILES, checked, members, windows, score
else:
    from scale import SOURCES, LIMIT, FILES, checked, members, windows, score

STEP = 25_000_000
POINTS = 24


def blocks(path, suffix):
    size = 0
    for f in members(path, suffix):
        for block in windows(f):
            yield block
            size += len(block)
            if size >= STEP * POINTS:
                return


def collect(exe, folder, name, codecs, workers):
    filename, suffix, _, _ = SOURCES[name]
    source = blocks(checked(folder, filename), suffix)
    series = []
    totals = {enc: [0, 0] for enc in codecs}
    size = 0
    with ThreadPoolExecutor(workers) as pool:
        results = pool.map(lambda b: score(exe, codecs, b), source, buffersize=2*workers)
        for count, (length, _, _, costs) in enumerate(results, 1):
            size += length
            for enc, pair in costs.items():
                totals[enc] = [a+b for a, b in zip(totals[enc], pair)]
            if size >= STEP * (len(series)+1):
                series.append(dict(source_bytes=size, requests=count, tokens=totals.copy()))
    if len(series) != POINTS:
        raise ValueError("incomplete coverage")
    print(name, size, totals, flush=True)
    return series


if __name__ == "__main__":
    import tiktoken
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--local", type=Path, required=True)
    parser.add_argument("--workers", type=int, default=6, choices=range(1, 17))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    exe = args.binary.resolve()
    codecs = {k: tiktoken.get_encoding(k) for k in ("o200k_base", "cl100k_base")}
    version = subprocess.check_output([exe, "--version"]).decode().strip()
    groups = {name: collect(exe, args.local, name, codecs, args.workers) for name in SOURCES}
    report = dict(version=version, reference=tiktoken.__version__, archives=FILES,
                  limit=LIMIT, step=STEP, groups=groups)
    args.output.write_text(json.dumps(report, indent=2)+"\n", encoding="utf8", newline="\n")
