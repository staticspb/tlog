"""Offline integrity checks and tables for the mixed-format replay."""
from collections import Counter
import json
from pathlib import Path

from .field import FILES
from .replay import CASES

HERE = Path(__file__).resolve().parent
PUBLIC = {"Elasticsearch": 24, "Sock Shop": 30, "Android": 24}
ENC = ("o200k_base", "cl100k_base")


def groups():
    report = json.loads((HERE.parent / "data/field.json").read_text(encoding="utf8"))
    rows = report["rows"]
    expected = {**PUBLIC, **dict.fromkeys(CASES, 1)}
    if (report["schema"] != 2 or report["files"] != FILES
            or report["previous"] != "0.1.0-dev.2" or report["current"] != "0.1.0-dev.5"
            or Counter(r["family"] for r in rows) != expected
            or len({r["sha256"] for r in rows}) != len(rows)):
        raise ValueError("unexpected paired inputs")
    public = [r for r in rows if r["family"] in PUBLIC]
    for family in PUBLIC:
        yield family, [r for r in public if r["family"] == family]
    yield "Public windows", public
    yield "Synthetic lab", [r for r in rows if r["family"] in CASES]


def totals(rows, enc):
    counts = Counter()
    for row in rows:
        v = row["tokens"][enc]
        counts.update(v)
        counts["grew"] += v["selected"] > v["source"]
        counts["regressed"] += v["selected"] > v["previous"]
    return counts


def summary():
    rows = dict(groups())["Public windows"]
    c = totals(rows, ENC[0])
    pct = lambda key: 100 * (1 - c[key] / c["source"])
    return (f"Across {len(rows)} [additional public samples](benchmarks/guides/field.md) from Elasticsearch, "
            f"Sock Shop and Android, the default saved {pct('default'):.2f}% of o200k_base tokens. "
            f"With `--tokenizer o200k_base` the savings rose from {pct('previous'):.2f}% "
            f"in dev.2 to {pct('selected'):.2f}% in dev.5. These samples are separate from the table above.")


def tables():
    sets = list(groups())
    out = ["| Family | Windows | Lines | Bytes | Four polls, bytes read |",
           "|---|---:|---:|---:|---:|"]
    for name, rows in sets:
        values = " | ".join(f"{sum(r[k] for r in rows):,}" for k in ("lines", "bytes", "read"))
        out.append(f"| {name} | {len(rows)} | {values} |")
    for enc in ENC:
        out += ["", f"### {enc}", "",
                "| Family | Source | dev.2 exact | dev.5 default | dev.5 exact | Savings vs source | Grew vs source | Grew vs dev.2 | Dictionary blocks |",
                "|---|---:|---:|---:|---:|---:|---:|---:|---:|"]
        for name, rows in sets:
            c = totals(rows, enc)
            saved = 100 * (1 - c["selected"] / c["source"])
            out.append(f"| {name} | {c['source']:,} | {c['previous']:,} | {c['default']:,} | "
                       f"{c['selected']:,} | {saved:.2f}% | {c['grew']} | {c['regressed']} | {c['dictionaries']} |")
        out += ["", "| Family | Resend history | Literal deltas | dev.2 deltas | dev.5 deltas | Saved vs literal | Saved vs dev.2 |",
                "|---|---:|---:|---:|---:|---:|---:|"]
        for name, rows in sets:
            c = totals(rows, enc)
            saved = 100 * (1 - c["delta"] / c["prior_delta"])
            literal = 100 * (1 - c["delta"] / c["literal_delta"])
            out.append(f"| {name} | {c['resend']:,} | {c['literal_delta']:,} | {c['prior_delta']:,} | "
                       f"{c['delta']:,} | {literal:.2f}% | {saved:.2f}% |")
    out += ["", "### Individual lab examples", "",
            "| Fixture | o200k input | dev.2 exact | dev.5 exact | cl100k input | dev.2 exact | dev.5 exact |",
            "|---|---:|---:|---:|---:|---:|---:|"]
    for r in dict(sets)["Synthetic lab"]:
        values = " | ".join(f"{r['tokens'][enc][key]:,}" for enc in ENC
                            for key in ("source", "previous", "selected"))
        out.append(f"| {r['family']} | {values} |")
    return "\n".join(out)
