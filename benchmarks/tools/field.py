"""Paired offline measurements. Only aggregate counts and fingerprints leave memory."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import tarfile
import zipfile

if __package__:
    from .replay import LAB, replay, run
else:
    from replay import LAB, replay, run

FILES = {
    "elasticsearch.tar.gz": "0c11428f9046d7839d80eb1fab0a4a6eb8a97f2184ef708900dab5534aae53d6",
    "RE3-SS.zip": "6c760fe241e7c4ec11c280a55388b2361ddb31e074c1b97893b11c8c334def08",
    "ABRLog_Dataset.zip": "d07ce32c6b71f46331b6d8c9e5f0ef8769b4dce357d62006acadbc8302a0d1b0",
}
LIMIT = 32768


def checked(folder, name):
    path = folder / name
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1048576), b""):
            h.update(chunk)
    if h.hexdigest() != FILES[name]:
        raise ValueError("wrong archive digest for " + name)
    return path


def samples(folder):
    for f in sorted(LAB.glob("*.log")):
        yield f.stem, f.read_bytes()
    with tarfile.open(checked(folder, "elasticsearch.tar.gz"), "r|gz") as archive:
        for item in archive:
            if item.isfile() and item.name == "elasticsearch/elasticsearch.log":
                with archive.extractfile(item) as f:
                    for i in range(24):
                        block = f.read(1048576)
                        start = block.index(b"\n") + 1 if i else 0
                        stop = block.rfind(b"\n", start, start + LIMIT) + 1
                        if not stop:
                            # Retain an oversized first record intact.
                            stop = block.index(b"\n", start) + 1
                        yield "Elasticsearch", block[start:stop]
                break
    for name, family, suffix, count in [
        ("RE3-SS.zip", "Sock Shop", "/logs.csv", 30),
        ("ABRLog_Dataset.zip", "Android", ".txt", 24),
    ]:
        with zipfile.ZipFile(checked(folder, name)) as z:
            members = sorted(z.infolist(), key=lambda m: hashlib.sha256(m.filename.encode()).digest())
            seen = set()
            for member in members:
                if not member.filename.endswith(suffix) or member.file_size < LIMIT:
                    continue
                with z.open(member) as f:
                    data = f.read(LIMIT)
                data = data[:data.rfind(b"\n") + 1]
                if len(data) < LIMIT // 2 or data in seen:
                    continue
                try:
                    data.decode("utf8")
                except UnicodeError:
                    continue
                seen.add(data)
                yield family, data
                if len(seen) == count:
                    break
            if len(seen) != count:
                raise ValueError("insufficient samples for " + family)


def check_dict(view, data, lines):
    source = data.split(b"\n")
    matches = list(re.finditer(rb"^@t dict L(\d+)-(\d+) (\d+)\n", view, re.M))
    last = 0
    for match in matches:
        first, end, count = map(int, match.groups())
        if not last < first <= end <= lines or not 1 <= count <= 52:
            raise ValueError("unexpected dictionary span")
        last = end
        expected = b"\n".join(source[first-1:end]) + b"\n"
        expand(view[match.end():], count, end - first + 1, expected)
    return len(matches)


def expand(body, count, lines, data):
    mapping = {b"~": b"~"}
    for _ in range(count):
        definition, body = body.split(b"\n", 1)
        alias, value = definition.split(b" ", 1)
        if not re.fullmatch(rb"~[a-zA-Z]", alias) or alias[1:] in mapping:
            raise ValueError("bad alias")
        mapping[alias[1:]] = json.loads(value).encode()
    parts = body.split(b"\n", lines)
    if len(parts) != lines + 1:
        raise ValueError("truncated dictionary body")
    body = b"\n".join(parts[:lines]) + b"\n"
    if re.sub(rb"~(.)", lambda m: mapping[m[1]], body, flags=re.S) != data:
        raise ValueError("dictionary expansion mismatch")


def session(exe, data, lines, strategy="auto"):
    deltas, reads = replay(exe, data, (lines + 1) // 2, strategy)
    # Normalize just the random generation ID in each header.
    return [b"@t delta 0123456789abcdef " + part.split(b" ", 3)[3]
            for part in deltas if part], reads


def measure(exe, previous, folder):
    import tiktoken
    if run(previous, b"", "--version").strip() != b"0.1.0-dev.2":
        raise ValueError("field replay requires the pre-dictionary baseline 26bb0c6 (dev.2)")
    encodings = {name: tiktoken.get_encoding(name) for name in ("o200k_base", "cl100k_base")}
    rows = []
    seen = set()
    for family, data in samples(folder):
        digest = hashlib.sha256(data).hexdigest()
        if digest in seen or not data:
            raise ValueError("duplicate or empty window")
        seen.add(digest)
        lines = data.count(b"\n")
        deltas, reads = session(exe, data, lines)
        literal, literal_reads = session(exe, data, lines, "raw")
        before, prior_reads = session(previous, data, lines)
        if not (reads == prior_reads == literal_reads):
            raise ValueError("changed cursor read volume")
        if [d.split(b"\n", 1)[0] for d in deltas] != [d.split(b"\n", 1)[0] for d in literal]:
            raise ValueError("different source ranges for literal and automatic delivery")
        prefixes = [data[:data.rfind(b"\n", 0, end) + 1]
                    for end in (len(data)//3, len(data)//3, len(data)-1, len(data))]
        default = run(exe, data)
        check_dict(default, data, lines)
        if run(previous, data) != run(exe, data, "--strategy", "basic"):
            raise ValueError("basic mode drift")
        row = dict(family=family, sha256=digest, bytes=len(data), lines=lines, read=reads, tokens={})
        for name, codec in encodings.items():
            flags = ["--tokenizer", name]
            def cost(text):
                return len(codec.encode_ordinary(text.decode("utf8")))
            old = cost(run(previous, data, *flags))
            selected = run(exe, data, *flags)
            new = cost(selected)
            stats = json.loads(run(exe, data, "stats", "--json", *flags))
            if check_dict(selected, data, lines) != stats["metrics"]["dict_blocks"]:
                raise ValueError("dictionary count mismatch")
            if (cost(data), new) != (stats["input_tokens"], stats["output_tokens"]):
                raise ValueError(f"token mismatch for {family} on {name}")
            row["tokens"][name] = dict(source=cost(data), previous=old, selected=new,
                                       default=cost(default), dictionaries=stats["metrics"]["dict_blocks"],
                                       resend=sum(map(cost, prefixes)), prior_delta=sum(map(cost, before)),
                                       literal_delta=sum(map(cost, literal)), delta=sum(map(cost, deltas)))
        rows.append(row)
        if len(rows) % 10 == 0:
            print(len(rows), "complete", flush=True)
    return dict(schema=2, reference=tiktoken.__version__, files=FILES, rows=rows,
                previous=run(previous, b"", "--version").decode().strip(),
                current=run(exe, b"", "--version").decode().strip())


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--previous", required=True, type=Path)
    parser.add_argument("--local", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    report = measure(args.binary.resolve(), args.previous.resolve(), args.local)
    args.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf8", newline="\n")
