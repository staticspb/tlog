"""Check two pinned public artifacts and simulate append boundaries in memory."""
import argparse
import hashlib
import io
import json
from pathlib import Path
from urllib.request import urlopen
from zipfile import ZipFile

SOURCES = {
    "aws-10k.txt": (
        "https://raw.githubusercontent.com/aws-samples/sample-webserver-logs-dataset/"
        "e0114267b3b8c6c039196474c139afd394da24c8/synthetic-webserver-logs-10k.txt",
        3874166,
        "ef16aaf6df03a035853df9a262edb5ece6954b8f742968c174178e7da3949229",
    ),
    "LogChunks.zip": (
        "https://zenodo.org/records/3632351/files/LogChunks.zip?download=1",
        24108826,
        "fa2e3d10fc700cfe06b92b286741666a6389b46548356da9f0679c0d89be7fa8",
    ),
}


def load(name, local):
    url, size, digest = SOURCES[name]
    with ((local / name).open("rb") if local else urlopen(url, timeout=90)) as stream:
        data = stream.read(size + 1)
    if len(data) != size or hashlib.sha256(data).hexdigest() != digest:
        raise ValueError(f"unexpected file size or checksum for {name}")
    return data


def replay(data):
    """A reference split for a growing byte stream. LF closes a physical line."""
    cursor = 0
    reconstructed = hashlib.sha256()
    boundaries = 0
    for end in range(4093, len(data) + 4093, 4093):
        # Simulate disjoint append calls, with unclosed bytes left pending.
        cut = data.rfind(b"\n", max(cursor, end - 4093), end) + 1
        if cut > cursor:
            reconstructed.update(data[cursor:cut])
            cursor = cut
            boundaries += 1
    pending = data[cursor:]
    reconstructed.update(pending)  # Explicit end of source, once.
    if b"\n" in pending or reconstructed.digest() != hashlib.sha256(data).digest():
        raise ValueError("append reference failed")
    return boundaries, int(bool(pending))


def check(local):
    aws = load("aws-10k.txt", local)
    lines = aws.splitlines()
    if len(lines) != 20014 or lines[13] != b"POST /_bulk":
        raise ValueError("unexpected AWS preamble")
    for i in range(14, len(lines), 2):
        if "index" not in json.loads(lines[i]) or "status" not in json.loads(lines[i + 1]):
            raise ValueError("unexpected AWS action or document")
    # Replay the bulk payload by physical line, independent of JSON boundaries. Never submit the bulk request.
    documents = aws.split(b"\n", 14)[14]
    batches, tails = replay(documents)
    with ZipFile(io.BytesIO(load("LogChunks.zip", local))) as archive:
        logs = [f for f in archive.infolist()
                if f.filename.startswith("LogChunks/logs/") and f.filename.endswith(".log")]
        if len(logs) != 797 or sum(f.file_size for f in logs) != 182494552:
            raise ValueError("unexpected LogChunks member list")
        for entry in logs:
            n, tail = replay(archive.read(entry))
            batches += n
            tails += tail
    return {
        "aws": {"documents": (len(lines) - 14) // 2, "preamble_lines": 14},
        "logchunks": {
            "logs": len(logs),
            "bytes": sum(f.file_size for f in logs),
            "languages": len({f.filename.split("/")[2] for f in logs}),
            "repositories": len({f.filename.split("/")[3] for f in logs}),
        },
        "reference_replay": {
            "append_bytes": 4093,
            "nonempty_lf_batches": batches,
            "sources_with_unterminated_tail": tails,
            "reconstructed_sources": len(logs) + 1,
        },
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--local", type=Path, help="folder with aws-10k.txt and LogChunks.zip")
    mode.add_argument("--fetch", action="store_true", help="read both public artifacts online")
    args = parser.parse_args()
    print(json.dumps(check(args.local), indent=2))
