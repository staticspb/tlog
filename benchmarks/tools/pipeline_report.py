"""Render the direct logging comparison from reviewed trials, offline."""
import json
import statistics
from .pipeline import CASES, PATHS, REPEATS, HERE, SOURCE, fingerprint

report = json.loads((HERE.parent / "data/pipeline.json").read_text(encoding="utf8"))
cases = report["cases"]


def check():
    if (report["schema"] != 1 or report["previous"] != "e170403"
            or report["harness"] != fingerprint(SOURCE.read_bytes()) or set(cases) != set(CASES)):
        raise ValueError("wrong pipeline report or example source")
    for name, paths in cases.items():
        if set(paths) != set(PATHS):
            raise ValueError("missing comparison")
        for path, reps in zip(PATHS, REPEATS[name]):
            trials = paths[path]["trials"]
            if len(trials) != (12 if reps else 0) or any(
                    t["events"] != reps * CASES[name] or t["ns"] <= 0
                    or t["bytes"] < 0 or t["allocs"] < 0 for t in trials):
                raise ValueError(f"incomplete trial data for {name}/{path}")
        for key in ("sha256", "tokens", "bytes"):
            if paths["staged"][key] != paths["direct"][key]:
                raise ValueError("different output for equivalent paths")
            if name in ("single", "immediate") and paths["json"][key] != paths["direct"][key]:
                raise ValueError("unexpected gain without grouping")


def series(row, metric="ns"):
    return [t[metric] / t["events"] for t in row["trials"]]


def med(row, metric="ns"):
    return statistics.median(series(row, metric))


def brief():
    check()
    rows = cases["orders"]
    raw, staged, direct = (rows[p] for p in PATHS[:3])
    src, dst = (row["tokens"]["o200k_base"] for row in (raw, direct))
    return (f"For 1,000 synthetic Go requests, the direct handler used **{dst:,} instead of {src:,} "
            f"tokens** ({100*(1-dst/src):.2f}% saved with o200k_base). Direct and staged compression "
            f"produced identical bytes. Median times were {med(raw):.0f} ns/event for plain JSON, "
            f"{med(direct):.0f} for direct TLOG and {med(staged):,.0f} for JSON followed by TLOG. "
            "Flushing every event saved zero tokens. See the [Go comparison and reproduction guide]"
            "(docs/logging.md) for conditions, verification and trade-offs.")


def tables():
    check()
    out = [f"Measured on {report['target']} with {report['go']} and tiktoken {report['reference']}. "
           "The previous direct handler is e170403. Direct and staged outputs were byte-identical "
           "in all five cases.", "",
           "| Case | Events | JSON bytes | Direct bytes | JSON o200k | Prior direct o200k | Direct o200k | Saved vs JSON | JSON cl100k | Direct cl100k |",
           "|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|"]
    for name, paths in cases.items():
        raw, direct, prev = (paths[p] for p in ("json", "direct", "previous"))
        a, b, c = (r["tokens"]["o200k_base"] for r in (raw, direct, prev))
        out.append(f"| {name} | {CASES[name]:,} | {raw['bytes']:,} | {direct['bytes']:,} | "
                   f"{a:,} | {c:,} | {b:,} | {100*(1-b/a):.2f}% | "
                   f"{raw['tokens']['cl100k_base']:,} | {direct['tokens']['cl100k_base']:,} |")
    raw, staged, new, old = (cases["orders"][p] for p in PATHS)
    wins = sum(a < b for a, b in zip(series(new), series(staged)))
    out += ["", "### Cost per event", "",
            f"For orders, staged took {med(staged)/med(new):.2f} times as long as direct "
            f"(direct won {wins}/12 trials). Direct took {100*(med(new)/med(raw)-1):.1f}% more time than plain JSON. "
            f"It allocated {100*(1-med(new,'bytes')/med(old,'bytes')):.1f}% fewer bytes and used "
            f"{100*(1-new['tokens']['o200k_base']/old['tokens']['o200k_base']):.1f}% fewer o200k tokens "
            "than the previous direct handler.", "",
            "| Case | Path | Median ns | Middle 50% of trials, ns | Events/s | Allocated B | Allocations |",
            "|---|---|---:|---:|---:|---:|---:|"]
    for name, paths in cases.items():
        for method, row in paths.items():
            if not row["trials"]:
                continue
            ns = med(row)
            lo, _, hi = statistics.quantiles(series(row), n=4, method="inclusive")
            out.append(f"| {name} | {method} | {ns:,.1f} | {lo:,.0f}–{hi:,.0f} | "
                       f"{1e9/ns:,.0f} | {med(row, 'bytes'):,.2f} | {med(row, 'allocs'):.3f} |")
    return "\n".join(out)
