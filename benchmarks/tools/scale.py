"""Score every selected source byte in bounded independent CLI requests."""
import argparse
from collections import deque
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import statistics
import subprocess
import tarfile
import zipfile

if __package__:
    from .field import FILES, checked
else:
    from field import FILES, checked

MIB = 1 << 20
LIMIT = 2 * MIB
SOURCES = {
    "Sock Shop": ("RE3-SS.zip", "/logs.csv", 30, 680133880),
    "Android": ("ABRLog_Dataset.zip", ".txt", 1012, 1221599973),
    "Elasticsearch": ("elasticsearch.tar.gz", "elasticsearch/elasticsearch.log", 1, 8565304619),
}


def members(path, suffix):
    if path.suffix == ".zip":
        with zipfile.ZipFile(path) as z:
            for item in sorted(z.infolist(), key=lambda x: x.filename):
                if item.filename.endswith(suffix):
                    with z.open(item) as f:
                        yield f
    else:
        with tarfile.open(path, "r|gz") as t:
            for item in t:
                if item.isfile() and item.name == suffix:
                    with t.extractfile(item) as f:
                        yield f


def windows(f):
    tail = b""
    while True:
        block = tail + f.read(LIMIT - len(tail))
        if not block:
            return
        if len(block) < LIMIT:
            yield block
            return
        end = block.rfind(b"\n") + 1
        if not end:
            raise ValueError("no line break within request limit")
        yield block[:end]
        tail = block[end:]


def score(exe, codecs, block):
    view = subprocess.check_output([exe], input=block, timeout=120)
    counts = {}
    for name, codec in codecs.items():
        counts[name] = [len(codec.encode_to_numpy(payload.decode("utf8"), disallowed_special=()))
                        for payload in (block, view)]
    return (len(block), len(view), block.count(b"\n") + int(not block.endswith(b"\n")), counts)


def suite(exe, folder, workers, codecs, name):
    filename, suffix, count, size = SOURCES[name]
    path = checked(folder, filename)
    queue = deque()
    rows = []
    digest = hashlib.sha256()
    seen = 0

    def collect():
        rows.append(queue.popleft().result())
        if len(rows) % 256 == 0:
            print(name, len(rows), "requests scored", flush=True)

    with ThreadPoolExecutor(workers) as pool:
        for f in members(path, suffix):
            seen += 1
            for block in windows(f):
                digest.update(block)
                queue.append(pool.submit(score, exe, codecs, block))
                if len(queue) >= workers * 2:
                    collect()
        while queue:
            collect()
    if seen != count or sum(row[0] for row in rows) != size:
        raise ValueError("incomplete source coverage")
    result = dict(files=seen, source_bytes=size, output_bytes=sum(row[1] for row in rows),
                  lines=sum(row[2] for row in rows), requests=len(rows), sha256=digest.hexdigest(),
                  tokens={})
    for enc in codecs:
        pairs = [row[3][enc] for row in rows]
        rates = [100 * (1 - v / raw) for raw, v in pairs]
        result["tokens"][enc] = dict(source=sum(x for x, _ in pairs), view=sum(y for _, y in pairs),
                                     grew=sum(x < 0 for x in rates), median=round(statistics.median(rates), 4),
                                     worst=round(min(rates), 4), best=round(max(rates), 4))
    print(name, result, flush=True)
    return result


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path, help="CLI or the compiled stream program with --continuous")
    parser.add_argument("--continuous", action="store_true", help="repeat the Go stream test three times")
    parser.add_argument("--local", type=Path, required=True)
    parser.add_argument("--workers", type=int, default=6, choices=range(1, 17))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    exe = args.binary.resolve()
    if args.continuous:
        trials = [json.loads(subprocess.check_output(
            [exe, args.local / SOURCES["Elasticsearch"][0]], timeout=1800)) for _ in range(3)]
        args.output.write_text(json.dumps(trials, indent=2) + "\n", encoding="utf8", newline="\n")
        return
    import tiktoken
    import numpy
    codecs = {k: tiktoken.get_encoding(k) for k in ("o200k_base", "cl100k_base")}
    version = subprocess.check_output([exe, "--version"]).decode().strip()
    data = dict(schema=1, version=version, reference=tiktoken.__version__, numpy=numpy.__version__,
                limit=LIMIT, archives=FILES, groups={})
    for name in SOURCES:
        data["groups"][name] = suite(exe, args.local, args.workers, codecs, name)
        args.output.write_text(json.dumps(data, indent=2) + "\n", encoding="utf8", newline="\n")


if __name__ == "__main__":
    main()
