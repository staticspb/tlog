"""Offline, deterministic figures from the same reviewed inputs as the tables."""
from html import escape
import json
from pathlib import Path
import statistics
from xml.etree import ElementTree

from . import field_report, pipeline_report
from .scale import LIMIT, SOURCES, FILES

BASE = Path(__file__).resolve().parents[1]
ENC = ("o200k_base", "cl100k_base")
O = ENC[0]
MIB = 1 << 20


def read(name):
    return json.loads((BASE / "data" / name).read_text(encoding="utf8"))


def scale():
    report, trials = read("scale.json"), read("continuous.json")
    stable = ("source_sha256", "output_sha256", "target", "go", "stats", "sample_interval_bytes", "heap_samples")
    if len(trials) != 3 or any(t["elapsed_ns"] <= 0 or t[k] != trials[0][k] for k in stable for t in trials):
        raise ValueError("inconsistent continuous stream results")
    stream = dict(trials[0], elapsed_ns=statistics.median(t["elapsed_ns"] for t in trials),
                  max_sampled_heap_object_bytes=max(t["max_sampled_heap_object_bytes"] for t in trials))
    groups = report["groups"]
    if (report["schema"] != 1 or report["archives"] != FILES or set(groups) != set(SOURCES)
            or report["limit"] != LIMIT or report["version"] != "0.1.0-dev.5"):
        raise ValueError("unexpected scale inputs")
    rows = []
    for name in ("Elasticsearch", "Android", "Sock Shop"):
        r = groups[name]
        if ((r["files"], r["source_bytes"]) != SOURCES[name][2:]
                or r["requests"] < r["files"] or r["requests"] * LIMIT < r["source_bytes"]
                or not 0 < r["lines"] <= r["source_bytes"]):
            raise ValueError("scale coverage mismatch")
        for enc in ENC:
            t = r["tokens"][enc]
            if (not 0 <= t["grew"] <= r["requests"] or min(t["source"], t["view"]) <= 0
                    or not t["worst"] <= t["median"] <= t["best"]):
                raise ValueError("invalid scale counters")
        rows.append(dict(name=name, **r))
    es = rows[0]
    if (stream["source_sha256"] != es["sha256"] or stream["stats"]["input_bytes"] != es["source_bytes"]
            or stream["stats"]["lines"] != es["lines"] or stream["sample_interval_bytes"] != 16*MIB
            or stream["heap_samples"] != es["source_bytes"] // (16*MIB)):
        raise ValueError("continuous replay and CLI coverage disagree")
    return rows, stream


def token_totals(rows, enc=O):
    return tuple(sum(r["tokens"][enc][k] for r in rows) for k in ("source", "view", "grew"))


def savings(a, b):
    return f"{100*(1-b/a):.2f}%"


def scale_tables(rows, stream):
    lines = ["| Collection | Files | Physical lines | Source bytes | View bytes | Requests |",
             "|---|---:|---:|---:|---:|---:|"]
    keys = ("files", "lines", "source_bytes", "output_bytes", "requests")
    total = dict(name="Combined", **{k: sum(r[k] for r in rows) for k in keys})
    for row in [*rows, total]:
        lines.append("| " + row["name"] + " | " + " | ".join(f"{row[k]:,}" for k in keys) + " |")
    for enc in ENC:
        lines += ["", f"### {enc}", "",
                  "| Collection | Original | View | Tokens saved | Weighted savings | Median per request | Worst | Grew |",
                  "|---|---:|---:|---:|---:|---:|---:|---:|"]
        for r in rows:
            c = r["tokens"][enc]
            a,b = c["source"],c["view"]
            lines.append(f"| {r['name']} | {a:,} | {b:,} | {a-b:,} | {savings(a,b)} | "
                         f"{c['median']:.2f}% | {c['worst']:.2f}% | {c['grew']:,} |")
        a,b,n = token_totals(rows, enc)
        lines.append(f"| Combined | {a:,} | {b:,} | {a-b:,} | {savings(a,b)} | – | – | {n:,} |")
    a,b = stream["stats"]["input_bytes"],stream["stats"]["output_bytes"]
    elapsed = stream["elapsed_ns"] / 1e9
    lines += ["", "### One continuous Go call", "",
              f"Elasticsearch covered {stream['stats']['lines']:,} lines in one call. "
              f"Output fell from {a:,} to {b:,} bytes ({savings(a,b)} saved). "
              f"The median of three runs was {elapsed:.2f} seconds ({a/MIB/elapsed:.1f} MiB/s). "
              f"The highest of {3*stream['heap_samples']:,} samples of Go heap objects was "
              f"{stream['max_sampled_heap_object_bytes']/MIB:.2f} MiB. "
              "The source digest and line count match the independent CLI replay."]
    return "\n".join(lines)


INK = "#122941"
MUTED = "#50667c"
TEAL = "#007c70"
BLUE = "#526f99"


def text(x, y, label, size=18, color=INK, bold=400, end=False):
    anchor = "end" if end else "start"
    return (f'<text x="{x}" y="{y}" fill="{color}" font-size="{size}" font-weight="{bold}" '
            f'text-anchor="{anchor}">{escape(str(label))}</text>')


def rect(x, y, w, h, color, radius=3):
    return f'<rect x="{x}" y="{y}" width="{w:.2f}" height="{h}" rx="{radius}" fill="{color}"/>'


def svg(title, desc, height, items):
    xml = "\n".join([
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1040 {height}" width="1040" height="{height}" '
        'role="img" aria-labelledby="title description" font-family="Segoe UI, Arial, sans-serif">',
        f'<title id="title">{escape(title)}</title><desc id="description">{escape(desc)}</desc>',
        rect(0,0,1040,height,"#f3f6fa",16), *items, "</svg>", ""])
    ElementTree.fromstring(xml)
    return xml


EXAMPLE_USD = 2


def input_cost(tokens):
    return f"${tokens * EXAMPLE_USD / 1e6:,.2f}"


def cost_chart(rows):
    raw, view, _ = token_totals(rows)
    delta = raw - view
    title = f"{input_cost(delta)} less in input costs"
    p = [text(34, 38, "TLOG   /   INPUT COST ESTIMATE", 17, MUTED, 700),
         text(1006, 38, f"${EXAMPLE_USD} per 1M input tokens   ·   o200k_base", 18, MUTED, 500, True),
         text(32, 91, title, 41, INK, 700),
         text(1006, 89, savings(raw, view) + " saved", 29, TEAL, 700, True),
         rect(28, 114, 984, 137, "#ffffff", 12)]
    for i, (name, value, color) in enumerate([("Original", raw, BLUE), ("TLOG", view, TEAL)]):
        y = 158 + 55*i
        p.extend([text(50, y, name, 21, INK, 600),
                  rect(163, y-22, 650*value/raw, 28, color, 5),
                  text(985, y, input_cost(value), 24, color, 700, True)])
    p.append(text(34, 290, "Estimated savings at the same log mix", 20, MUTED, 600))
    for i, (label, amount) in enumerate([("100M tokens", 100_000_000), ("1B tokens", 1_000_000_000),
                                        ("Full benchmark", raw)]):
        x = 34 + 330*i
        p.extend([text(x, 333, label, 19, INK, 500),
                  text(x, 372, input_cost(amount*delta/raw), 30, TEAL, 700)])
    desc = f"At the example price, original {input_cost(raw)}, TLOG {input_cost(view)}. Both bars start at zero."
    return svg(title, desc, 402, p)


def volume_chart(rows):
    a,b,n = token_totals(rows)
    size = sum(r["source_bytes"] for r in rows)
    count = sum(r["requests"] for r in rows)
    title = (f"{(a-b)/1e9:.2f} billion fewer tokens" if a-b >= 1e9 else f"{(a-b)/1e6:,.1f} million fewer tokens")
    p = [text(32,36,"TLOG  /  LARGE LOGS  ·  o200k_base",16,MUTED,600),
         text(32,87,title,39,INK,700),
         text(1008,82,savings(a,b)+" saved",28,TEAL,700,True),
         text(32,122,f"{size/1e9:.2f} GB    ·    {sum(r['lines'] for r in rows):,} lines    ·    "
              f"{count:,} independent requests    ·    Default byte selection",18,MUTED),
         rect(30,147,980,241,"#ffffff",10),
         text(50,181,"Collection",17,MUTED,600),text(401,181,"Share of original tokens",17,MUTED,600),
         text(794,181,"View tokens",17,MUTED,600,True),text(984,181,"Saved",17,MUTED,600,True)]
    for i,r in enumerate(rows):
        y=222+i*61
        src,view,_ = token_totals([r])
        p += [text(50,y,r["name"],20,INK,600),rect(227,y-16,370,19,"#ccebe1"),
              rect(227,y-16,370*view/src,19,BLUE),text(794,y,f"{view:,}",19,INK,500,True),
              text(984,y,savings(src,view),22,TEAL,700,True)]
    p += [rect(32,414,15,15,BLUE),text(57,428,"Retained",17,MUTED),
          rect(165,414,15,15,"#ccebe1"),text(190,428,"Saved",17,MUTED),
          text(1008,428,f"{n:,} requests grew. Each bar starts at zero and spans its own input.",17,MUTED,400,True)]
    return svg(title,f"From {a:,} to {b:,} tokens. {n} requests grew.",450,p)


def go_chart():
    paths = pipeline_report.cases["orders"]
    title = "1,000 Go requests"
    p = [text(32,49,title,30,INK,700),text(1008,46,"12 trials     /     Windows x64     /     Go 1.27",16,MUTED,500,True),
         text(228,95,"Payload · o200k_base tokens",18,MUTED,600),
         text(644,95,"Median time · ns per event",18,MUTED,600)]
    entries = [(label,paths[k]["tokens"][O],pipeline_report.med(paths[k]))
               for k,label in (("json","Plain JSON"),("staged","JSON + TLOG"),("direct","Direct TLOG"))]
    for i,(label,tokens,ns) in enumerate(entries):
        color = TEAL if i==2 else BLUE
        y=143+i*53
        p += [text(32,y,label,20,INK,600),rect(228,y-18,273*tokens/max(v[1] for v in entries),21,color),
              text(591,y,f"{tokens:,}",19,INK,600,True),rect(644,y-18,268*ns/max(v[2] for v in entries),21,color),
              text(1008,y,f"{ns:,.1f}",19,INK,600,True)]
    p.append(text(32,300,"Same events and complete delivery. An immediate flush after every event saved zero tokens.",18,MUTED))
    return svg(title,"Lower is better on both axes. Direct and staged produce the same output.",328,p)


def dashboard(rows, stream, cli, latency):
    groups = dict(field_report.groups())
    field = {name:{e:field_report.totals(rs,e) for e in ENC}
             for name,rs in groups.items() if name!="Synthetic lab"}
    go = {}
    for scenario,paths in pipeline_report.cases.items():
        go[scenario] = {}
        for name,row in paths.items():
            stats = dict(tokens=row["tokens"], bytes=row["bytes"], ns=None, bytesCost=None, allocs=None)
            if row["trials"]:
                lo,_,hi = statistics.quantiles(pipeline_report.series(row), n=4,method="inclusive")
                stats.update(ns=pipeline_report.med(row), low=lo, high=hi,
                             bytesCost=pipeline_report.med(row,"bytes"), allocs=pipeline_report.med(row,"allocs"))
            go[scenario][name]=stats
    def cases(items, label, source):
        return [dict(label=r[label], **{e:[r["tokens"][e][source], r["tokens"][e]["selected"]] for e in ENC})
                for r in items]
    data = dict(examplePrice=EXAMPLE_USD, scale=rows, stream=stream, field=field, go=go, cli=cases(cli,"dataset","input"),
                lab=cases(groups["Synthetic lab"],"family","source"),
                latency=[dict(mib=v["history_mib"],idle=v["idle"]["p50_ms"],one=v["one"]["p50_ms"],
                              tail=v["one"]["p95_ms"],read=v["one"]["max_read"]) for v in latency["cases"]])
    template=(BASE / "tools/dashboard.html").read_text(encoding="utf8")
    logo = (BASE.parent / "docs/brand/tlog-on-dark.svg").read_text(encoding="utf8").strip()
    template = template.replace("__TLOG_LOGO__", logo)
    return template.replace("__TLOG_DATA__",json.dumps(data, separators=(",",":")).replace("<", "\\u003c"))


def render(rows, stream, cli, latency, check):
    for name,content in (("charts/cost.svg",cost_chart(rows)), ("charts/volume.svg",volume_chart(rows)), ("charts/go.svg",go_chart()),
                         ("index.html",dashboard(rows,stream,cli,latency))):
        path = BASE / name
        if check:
            if not path.is_file() or path.read_text(encoding="utf8") != content:
                raise SystemExit(f"Stale benchmark figure: {name}")
        else:
            path.parent.mkdir(exist_ok=True)
            path.write_text(content, encoding="utf8", newline="\n")
