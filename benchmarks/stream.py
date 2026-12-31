"""Check bounded reads across fresh processes. Large files are opt-in."""
import argparse
import json
import math
import os
import platform
import subprocess
import tempfile
import time
from pathlib import Path


def quantiles(samples):
    a = sorted(samples)
    return {f"p{q}_ms": round(a[math.ceil(len(a) * q / 100) - 1], 3)
            for q in (50, 95, 99)}


def measure(exe, size, count):
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "worker.log"
        block = (b"INFO " + b"x" * 1018 + b"\n") * 1024
        with path.open("wb") as f:
            for _ in range(size):
                f.write(block)
        env = dict(os.environ, TLOG_STATE_DIR=folder)

        def poll():
            start = time.perf_counter_ns()
            result = subprocess.run([exe, path, "--session", "perf", "--new", "--json"],
                                    env=env, capture_output=True, check=True, timeout=180)
            elapsed = (time.perf_counter_ns() - start) / 1e6
            return json.loads(result.stderr), elapsed, result.stdout

        info, initial, _ = poll()
        if info["metrics"]["lines"] != size * 1024:
            raise ValueError("initial scan failed")
        out = {"history_mib": size, "initial_ms": round(initial, 3)}
        for name, data in [("idle", b""), ("one", b"INFO request=A status=200\n"),
                           ("burst", b"INFO request=B status=201\n" * 64)]:
            samples = []
            read = []
            for _ in range(count):
                if data:
                    with path.open("ab") as f:
                        f.write(data)
                info, elapsed, text = poll()
                samples.append(elapsed)
                read.append(info["source_bytes_read"])
                if info["metrics"]["lines"] != data.count(b"\n") or bool(text) != bool(data):
                    raise ValueError("incorrect delivery")
            budget = 8192 if not data else 3 * 8192 + 2 * len(data)
            if max(read) > budget:
                raise ValueError("history reread")
            out[name] = dict(quantiles(samples), max_read=max(read), timings_ms=[round(t, 3) for t in samples])
        out["checkpoint_bytes"] = next(Path(folder).glob("*.json")).stat().st_size
        return out


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--large", action="store_true")
    parser.add_argument("--count", type=int, default=10)
    parser.add_argument("--output", type=Path, required=True)
    a = parser.parse_args()
    sizes = [1, 16, 256, 1024] if a.large else [1]
    report = {"platform": platform.system(), "runs": a.count,
              "cases": [measure(a.binary.resolve(), n, a.count) for n in sizes]}
    a.output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf8")
