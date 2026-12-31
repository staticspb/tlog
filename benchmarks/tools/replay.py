"""Local, byte-oriented archive and growing-file checks. Never print log content."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

LAB = Path(__file__).resolve().parents[2] / "examples" / "lab"
CASES = {
    "gateway": (8, "504"),
    "services": (8, "DB_LOST"),
    "search": (8, "STALE_SHARD"),
    "kube": (8, "ImagePullBackOff"),
    "postgres": (8, "40P01"),
    "redis": (8, "DISK_FULL"),
    "syslog": (8, "DOWN"),
    "mobile": (8, "ANR"),
    "spans": (8, "8700"),
    "unicode": (8, "拒绝"),
    "java": (8, "ReadTimeout"),
    "python": (5, "cart_id"),
    "out-of-order": (4, "LATE"),
    "build": (19, "LINK_FAIL"),
    "markers": (2, "FORGED"),
    "tiny": (2, "137"),
}


def run(exe, data, *args):
    return subprocess.check_output([exe, *args], input=data, timeout=60)


def replay(exe, data, line, strategy="auto"):
    if not data.endswith(b"\n"):
        raise ValueError("expected complete LF records")
    packed = run(exe, data, "pack")
    run(exe, packed, "verify")
    if run(exe, packed, "unpack") != data:
        raise ValueError("archive mismatch")
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "source.log"
        env = dict(os.environ, TLOG_STATE_DIR=folder)
        session = ["--session", "trial"]
        start = sent = read = 0
        generation = None
        views = []
        # Withhold a terminating LF across two process restarts.
        for end in (len(data) // 3, len(data) // 3, len(data) - 1, len(data)):
            with path.open("ab") as f:
                f.write(data[sent:end])
            sent = end
            stop = data.rfind(b"\n", 0, end) + 1
            p = subprocess.run([exe, path, *session, "--new", "--json", "--strategy", strategy],
                               env=env, capture_output=True, check=True, timeout=60)
            m = json.loads(p.stderr)
            generation = generation or m["generation"]
            first = 1 + data.count(b"\n", 0, start)
            header = f"@t delta {generation} L{first} bytes [{start},{stop})\n".encode()
            if (m["generation"] != generation or m["from_byte"] != start or m["to_byte"] != stop
                    or m["first_line"] != first or m["pending_bytes"] != end - stop
                    or m["metrics"]["lines"] != data.count(b"\n", start, stop)
                    or m["metrics"]["input_bytes"] != stop - start
                    or (not p.stdout.startswith(header) if stop > start else bool(p.stdout))):
                raise ValueError("delta mismatch")
            read += m["source_bytes_read"]
            views.append(p.stdout)
            start = stop
        evidence = subprocess.check_output(
            [exe, "show", path, "--lines", str(line), *session, "--generation", generation],
            env=env, timeout=60)
        if evidence != data.split(b"\n")[line - 1] + b"\n":
            raise ValueError("evidence mismatch")
        return views, read


def check(exe):
    if set(CASES) != {f.stem for f in LAB.glob("*.log")}:
        raise ValueError("fixture list drift")
    guide = (LAB.parent / "README.md").read_text(encoding="utf8")
    for name, (line, tag) in CASES.items():
        data = (LAB / (name + ".log")).read_bytes()
        signal = tag.encode()
        if (data.count(signal) != 1 or signal not in data.split(b"\n")[line - 1]
                or not any(f"/{name}.log)" in row and row.endswith(f"| {line} | `{tag}` |")
                           for row in guide.splitlines())):
            raise ValueError(f"stale answer for {name}")
        views, _ = replay(exe, data, line)
        if any(signal not in text for text in [b"".join(views), run(exe, data),
                                               run(exe, data, "--tokenizer", "o200k_base"),
                                               run(exe, data, "--tokenizer", "cl100k_base")]):
            raise ValueError(f"signal missing in {name}")
    print(f"{len(CASES)} lab cases passed, including archive and cursor checks.")


if __name__ == "__main__":
    check(Path(sys.argv[1]).resolve())
