"""Build one local preview ZIP and checksum. Never publishes anything."""
import argparse
import hashlib
import json
import os
import posixpath
import re
from pathlib import Path
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]


def portable_markdown(name, content, included):
    """Keep local links usable when the preview omits source-only files."""
    def resolve(match):
        label, url = match.groups()
        if "://" in url or url.startswith("#"):
            return match[0]
        target = posixpath.normpath(posixpath.join(posixpath.dirname(name), url.split("#")[0]))
        if target == "docs/portable.md":
            return f"[{label}]({posixpath.relpath('START.md', posixpath.dirname(name) or '.')})"
        if target in included:
            return match[0]
        return f"{label} (source checkout)"
    return re.sub(r"\[([^\]\n]+)\]\(([^)\n]+)\)", resolve, content.decode("utf8")).encode("utf8")


def package(target, dest):
    system, arch = target.split("/")
    name = "tlog" + (".exe" if system == "windows" else "")
    dest.mkdir(parents=True, exist_ok=True)
    path = dest / f"tlog-{system}-{arch}.zip"
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
    with tempfile.TemporaryDirectory() as folder:
        binary = Path(folder) / name
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w",
                        "-o", binary, "./cmd/tlog"], cwd=ROOT, env=env, check=True)
        paths = ["LICENSE", "THIRD_PARTY.md", "README.md", "AGENTS.md",
                 "docs/cli.md", "docs/spec.md", "benchmarks/guides/cli.md", "benchmarks/guides/corpora.md",
                 "examples/quickstart/repeated.log", "examples/quickstart/events.jsonl", "examples/quickstart/retry.log"]
        paths.extend(["examples/README.md", "benchmarks/README.md", "benchmarks/guides/field.md", "docs/logging.md"])
        paths.extend(f"benchmarks/charts/{kind}-{mode}.svg" for kind in ("cost", "speed") for mode in ("light", "dark"))
        paths.extend(["benchmarks/index.html", "benchmarks/charts/volume.svg", "benchmarks/charts/go.svg",
                      "benchmarks/guides/scale.md"])
        paths.extend(f"docs/brand/tlog-on-{theme}.{ext}" for theme in ("light", "dark")
                     for ext in ("svg", "png"))
        paths.extend(p.relative_to(ROOT).as_posix() for p in sorted((ROOT / "examples/lab").glob("*.log")))
        files = [(x, (ROOT / x).read_bytes()) for x in paths]
        orders = subprocess.check_output(
            ["go", "run", "./examples/compare", "-case", "orders", "-path", "json"], cwd=ROOT)
        report = json.loads((ROOT / "benchmarks/data/pipeline.json").read_text(encoding="utf8"))
        if hashlib.sha256(orders).hexdigest() != report["cases"]["orders"]["json"]["sha256"]:
            raise ValueError("stale orders fixture")
        files.append(("examples/quickstart/orders.jsonl", orders))
        files += [(name, binary.read_bytes()), ("START.md", (ROOT / "docs/portable.md").read_bytes())]
        included = {label for label, _ in files}
        with zipfile.ZipFile(path, "w") as archive:
            for label, data in files:
                if label.endswith(".md"):
                    data = portable_markdown(label, data, included)
                item = zipfile.ZipInfo(label, (2026, 1, 1, 0, 0, 0))
                item.create_system = 3
                item.external_attr = (0o100755 if label == name else 0o100644) << 16
                archive.writestr(item, data, compress_type=zipfile.ZIP_DEFLATED)
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    path.with_suffix(".zip.sha256").write_text(f"{digest}  {path.name}\n", encoding="ascii", newline="\n")
    print(path.name, digest)


if __name__ == "__main__":
    p = argparse.ArgumentParser()
    p.add_argument("target", choices=[f"{osname}/{arch}" for osname in ("windows", "darwin", "linux")
                                      for arch in ("amd64", "arm64")])
    p.add_argument("--dest", type=Path, default=ROOT / "dist")
    args = p.parse_args()
    package(args.target, args.dest)
