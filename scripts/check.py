"""Run local checks without external logs, model calls or optional npm tools."""
import json
import io
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
os.chdir(ROOT)


def run(*args, **kw):
    subprocess.run(args, check=True, **kw)


def require(value, message):
    if not value:
        raise SystemExit(message)


def docs():
    for doc in [*ROOT.glob("*.md"), *ROOT.glob("docs/**/*.md"), *ROOT.glob("examples/**/*.md"),
                *ROOT.glob("benchmarks/*.md"), *ROOT.glob("benchmarks/guides/*.md"),
                *ROOT.glob("benchmarks/evaluation/*.md")]:
        text = doc.read_text(encoding="utf8")
        if doc.name == "AGENTS.md":
            sections = re.findall(r"^## .+$", text, re.M)
            require(len(sections) == len(set(sections)), "duplicate agent instructions")
        require(text.count("```") % 2 == 0, f"incomplete code block in {doc.name}")
        for asset in re.findall(r'(?:src|srcset)="((?:docs/brand/|(?:benchmarks/|\.\./)charts/)[^"]+)"', text):
            require((doc.parent / asset).is_file(), f"missing image {asset}")
        for link in re.findall(r"\]\(([^)]+)\)", text):
            if "://" not in link:
                target = doc.parent / link.split("#")[0]
                require(target.exists(), f"missing {link} in {doc.name}")
    run(sys.executable, "benchmarks/report.py", "--check")


def check_scale_windows():
    sys.path.insert(0, str(ROOT / "benchmarks"))
    from tools.scale import LIMIT, windows

    line = "注文".encode() * 300 + b"\r\n"
    data = line * (2 * LIMIT // len(line) + 1) + b"without newline"
    for source in (b"", b"\n", data, b"x\n" * (LIMIT // 2), b"a\n" + data):
        parts = list(windows(io.BytesIO(source)))
        require(b"".join(parts) == source, "scale request dropped or repeated bytes")
        require(all(0 < len(p) <= LIMIT for p in parts), "request exceeds scale limit")
        require(all(p.endswith(b"\n") for p in parts[:-1]), "split a physical line")


def smoke(exe, folder):
    env = dict(os.environ, TLOG_STATE_DIR=folder)

    def cli(*args, data=b""):
        return subprocess.check_output([exe, *args], input=data, env=env, timeout=30)

    for s in ("--session", "--strategy", "--tokenizer", "--new", "--batch-lines", "verify"):
        require(s.encode() in cli("--help"), f"help missing {s}")
    sample = cli("examples/quickstart/repeated.log").decode()
    require(sample in Path("docs/cli.md").read_text(encoding="utf8"), "CLI guide view drift")
    tail = b"X" * 8192
    require(cli("show", "--lines", "2", data=b"start\n" + tail) == tail, "final full buffer")
    require(json.loads(cli("stats", "examples/quickstart/events.jsonl"))["version"] == 1, "stats schema")
    ansi = (b"\x1b[31mFAIL\x1b[0m progress=0\rprogress=1 ~a\n" * 64) + b"ERROR req=A status=504\n"
    coded = cli("--strategy", "ansi", data=ansi)
    require(coded.startswith(b"@t ansi L1-65 ") and b"\x1b" not in coded
            and b"status=504" in coded and b"~~a" in coded, "terminal evidence drift")
    b = bytes(range(256)) * 513 + b"\x00\r\n\xff"
    arc = cli("pack", data=b)
    cli("verify", data=arc)
    require(cli("unpack", data=arc) == b, "round trip")
    log = Path(folder) / "新しい.log"
    lines = Path("examples/quickstart/retry.log").read_bytes().splitlines(keepends=True)
    expected = [(b"A", b"504"), (b"B", b"200"), (b"A", b"504"), (b"B", b"200"), (b"A", b"200")]
    require([re.findall(rb"req=(\w+) .*status=(\d+)", line) for line in lines] == [[pair] for pair in expected],
            "README retry sequence drift")
    require(cli("show", "examples/quickstart/retry.log", "--lines", "1-5") == b"".join(lines),
            "README retry source lookup")
    chunks = [b"".join(lines[:3]), b"", b"", lines[3] + lines[4][:9], lines[4][9:]]
    for chunk, count in zip(chunks, [3, 0, 0, 1, 1]):
        with log.open("ab") as f:
            f.write(chunk)
        result = cli(log, "--session", "test", "--new")
        require(len(result.splitlines()) == count + bool(count), "incorrect delta")
    state = json.loads(cli("--session", "test", "--status"))
    retrieved = cli("show", log, "--lines", "5", "--session", "test", "--generation", state["generation"])
    require(retrieved == lines[-1], "wrong evidence")
    ok = b"INFO worker is healthy\n"
    rare = b"ERROR id=7 database timeout\n"
    stress = ok * 499999 + rare + ok * 500000
    evidence = cli(data=stress)
    require(evidence.count(rare) == 1 and cli("show", "--lines", "500000", data=stress) == rare,
            "rare event missing or out of position")
    run(sys.executable, "benchmarks/evaluation/tasks.py", exe)
    run(sys.executable, "benchmarks/tools/replay.py", exe)
    run(sys.executable, "benchmarks/tools/stream.py", exe, "--count", "2", "--output",
        Path(folder) / "smoke.json")


if __name__ == "__main__":
    docs()
    check_scale_windows()
    require(not subprocess.check_output(["gofmt", "-l", "."]).strip(), "run gofmt")
    run("go", "mod", "verify")
    run("go", "vet", "./...")
    run("go", "test", "-count=1", "./...")
    with tempfile.TemporaryDirectory() as folder:
        exe = Path(folder) / "tlog.exe"
        run("go", "build", "-trimpath", "-o", exe, "./cmd/tlog")
        smoke(exe, folder)
        compare = Path(folder) / "compare.exe"
        run("go", "build", "-trimpath", "-o", compare, "./examples/compare")
        run(sys.executable, "benchmarks/tools/pipeline.py", compare, "--cli", exe)
    print("Documentation, tests, CLI and incremental smoke checks passed.")
