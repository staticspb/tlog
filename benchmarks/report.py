"""Regenerate release-facing evidence from local machine-readable results."""
import argparse
import json
import statistics
from pathlib import Path

from tools import charts, field_report, pipeline_report

BASE = Path(__file__).resolve().parent
ROOT = BASE.parent
report = json.loads((BASE / "data/results.json").read_text(encoding="utf8"))
cases = report["results"]
stream = json.loads((BASE / "data/stream.json").read_text(encoding="utf8"))
start, end = "<!-- measurements -->", "<!-- /measurements -->"


def totals(rows, enc):
    src = sum(r["tokens"][enc]["input"] for r in rows)
    dst = sum(r["tokens"][enc]["selected"] for r in rows)
    return f"{src:,} | {dst:,} | {100 * (1 - dst/src):.2f}%"


def brief():
    groups = [
        ("HTTP, 1,000 synthetic", cases[:1]),
        ("AWS, 1,000 documents", cases[6:7]),
        ("CI, 12 prior holdout projects", [r for r in cases if r.get("split") == "holdout"]),
        (f"All {len(cases)} inputs", cases),
    ]
    rows = ["| Input | Original | View | Savings |", "|---|---:|---:|---:|"]
    rows += [f"| {name} | {totals(group, 'o200k_base')} |" for name, group in groups]
    a = report["aggregate"]["o200k_base"]
    rows += ["", f"Whole-text `o200k_base` counts with token selection. {a['expanded']} of "
             f"{a['samples']} inputs grew. Median savings were {a['median']:.2f}%. "
             "The suite includes overlapping representations. See [results and limitations]"
             "(benchmarks/guides/cli.md). No model accuracy measurements yet."]
    return "\n".join(rows)


def tables():
    p = ["| Dataset | Split | o200k in | o200k out | Savings | cl100k in | cl100k out | Savings |",
         "|---|---|---:|---:|---:|---:|---:|---:|"]
    for row in cases:
        p.append(f"| {row['dataset']} | {row.get('split', 'development')} | "
                 f"{totals([row], 'o200k_base')} | {totals([row], 'cl100k_base')} |")
    p += ["", "| Encoding | Samples | Weighted savings | Mean | Median | Worst | Best | Grew |",
          "|---|---:|---:|---:|---:|---:|---:|---:|"]
    for enc, a in report["aggregate"].items():
        metrics = " | ".join(f"{a[k]:.2f}%" for k in ("weighted", "mean", "median", "worst", "best"))
        p.append(f"| {enc} | {a['samples']} | {metrics} | {a['expanded']} |")
    p += ["", "### Paired comparison against 26bb0c6", "",
          "| Inputs | Encoding | Original | Previous | Current | Current vs original | Grew vs original |",
          "|---|---|---:|---:|---:|---:|---:|"]
    for label, group in [("Original suite (38)", cases[:38]),
                         ("Previous CI holdout (6)", cases[32:38]),
                         ("Historical CI holdout (12)", cases[38:]),
                         ("All CI (42)", cases[8:]), ("Full suite (50)", cases)]:
        for enc in report["aggregate"]:
            rows = [r["tokens"][enc] for r in group]
            src, old, new = (sum(v[k] for v in rows) for k in ("input", "previous", "selected"))
            expanded = sum(v["selected"] > v["input"] for v in rows)
            p.append(f"| {label} | {enc} | {src:,} | {old:,} | {new:,} | "
                     f"{100 * (1-new/src):.2f}% savings | {expanded} |")
    p += ["", "### Synthetic HTTP views by information contract", "",
          "| Representation | 1,000 events | 3,000 events |", "|---|---:|---:|"]
    for key in ("input", "runs", "rows", "auto", "selected", "csv", "toon", "ctxfold",
                "tokenfold", "logpare_summary"):
        counts = [f"{r['tokens']['o200k_base'][key]:,}" for r in cases[:2]]
        p.append(f"| {key} | {counts[0]} | {counts[1]} |")
    p += ["", "### Append latency including a fresh CLI process", "",
          "| History MiB | Initial ms | Idle p50 ms | One p50 ms | One p95 ms | Burst p50 ms | Max bytes read for one |",
          "|---:|---:|---:|---:|---:|---:|---:|"]
    for c in stream["cases"]:
        p.append(f"| {c['history_mib']} | {c['initial_ms']} | {c['idle']['p50_ms']} | "
                 f"{c['one']['p50_ms']} | {c['one']['p95_ms']} | {c['burst']['p50_ms']} | "
                 f"{c['one']['max_read']:,} |")
    p += ["", "### Median in-memory microbenchmarks", "",
          "| Workload | Runs | MB/s | ns/op | Bytes allocated/op | Allocations/op |",
          "|---|---:|---:|---:|---:|---:|"]
    samples = {}
    for line in (BASE / "data/speed.txt").read_text(encoding="utf8").splitlines():
        if not line.startswith("Benchmark"):
            continue
        label, count, *fields = line.split()
        samples.setdefault(label.rsplit("-", 1)[0], []).append(
            {unit: float(value) for value, unit in zip(fields[::2], fields[1::2])})
    for name in ("BenchmarkEngine/auto", "BenchmarkTerminal/auto", "BenchmarkWriter/direct", "BenchmarkWriter/json",
                 "BenchmarkField/services", "BenchmarkField/search", "BenchmarkField/syslog"):
        group = samples[name]
        def metric(key):
            if key not in group[0]:
                return "–"
            return f"{statistics.median(r[key] for r in group):,}"
        p.append(f"| {name} | {len(group)} | {metric('MB/s')} | {metric('ns/op')} | "
                 f"{metric('B/op')} | {metric('allocs/op')} |")
    return "\n".join(p)


def update(path, content, check):
    old = path.read_text(encoding="utf8")
    if old.count(start) != 1 or old.count(end) != 1:
        raise SystemExit(f"Missing markers in {path.name}")
    new = old.split(start)[0] + start + "\n" + content + "\n" + end + old.split(end)[1]
    if check and old != new:
        raise SystemExit(f"Stale report in {path.name}")
    if not check:
        path.write_text(new, encoding="utf8", newline="\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    if len(cases)!=50 or not report.get("previous_sha256") or not report["comparisons"]:
        raise SystemExit("Expected full paired suite with Node baselines")
    if [r["dataset"] for r in cases[8:]] != [f"ci-{n:02}" for n in range(1,43)]:
        raise SystemExit("Unexpected CI sample order")
    if [r.get("split")=="holdout" for r in cases] != [False]*38+[True]*12:
        raise SystemExit("Unexpected holdout split")
    rows, stream_run = charts.scale()
    pipeline_report.check()
    charts.render(rows, stream_run, cases, stream, args.check)
    a, b, n = charts.token_totals(rows)
    public = dict(field_report.groups())["Public windows"]
    delta = field_report.totals(public, "o200k_base")
    savings = charts.savings(delta["literal_delta"], delta["delta"])
    es = next(r for r in rows if r["name"] == "Elasticsearch")
    raw, view, _ = charts.token_totals([es])
    overview = (f"## One Elasticsearch log, {es['lines']:,} lines\n\n"
                f"Reading every line of this {es['source_bytes']/1e9:.2f} GB public log through TLOG "
                f"saved **{raw-view:,} tokens ({charts.savings(raw, view)})**. "
                f"We split the file at line boundaries into {es['requests']:,} independent chunks "
                "of up to 2 MiB and counted `o200k_base` tokens across all chunks.\n\n"
                "| Public logs | Original tokens | TLOG tokens | Saved |\n"
                "|---|---:|---:|---:|\n"
                f"| Elasticsearch | {raw:,} | {view:,} | {charts.savings(raw, view)} |\n"
                f"| All three collections including Elasticsearch | {a:,} | {b:,} | {charts.savings(a, b)} |\n\n"
                f"Across {sum(r['files'] for r in rows):,} files ({sum(r['source_bytes'] for r in rows)/1e9:.2f} GB), "
                f"{n} of {sum(r['requests'] for r in rows):,} chunks grew with the default byte-based selection. "
                "Elasticsearch drives most of the [gain over dev.4](benchmarks/guides/scale.md#what-changed-since-dev4). These counts measure token cost only. No model was called.\n\n"
                "<details>\n<summary>Compare Elasticsearch, Android and Sock Shop</summary>\n\n"
                "![Token savings by log collection](benchmarks/charts/volume.svg)\n\n"
                f"A [separate four-poll test](benchmarks/guides/field.md) saved **{savings}** "
                f"over plain text with the same cursor on {len(public)} short samples.\n\n"
                "See [datasets and methodology](benchmarks/guides/scale.md) or open the "
                "[interactive report](benchmarks/index.html) locally after extraction.\n\n</details>")
    update(ROOT / "README.md", overview, args.check)
    update(BASE / "guides/scale.md", charts.scale_tables(rows, stream_run), args.check)
    summary = ("### Go logging\n\n![Go logging paths](charts/go.svg)\n\n" + pipeline_report.brief()
               + "\n\n### CLI regression\n\n" + brief() + "\n\n" + field_report.summary())
    update(BASE / "README.md", summary.replace("(benchmarks/guides/", "(guides/").replace(
        "(docs/logging.md)", "(../docs/logging.md)"), args.check)
    update(ROOT / "docs/logging.md", pipeline_report.tables(), args.check)
    update(ROOT / "benchmarks/guides/field.md", field_report.tables(), args.check)
    update(ROOT / "benchmarks/guides/cli.md", tables(), args.check)
