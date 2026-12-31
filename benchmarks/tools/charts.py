"""Offline, deterministic figures from the same reviewed inputs as the tables."""
from html import escape
import json
import math
from pathlib import Path
import statistics
from xml.etree import ElementTree

from . import field_report, pipeline_report
from .volume import STEP, POINTS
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


# Shell wordmark colors and companion colors for data graphics.
INK = "#102940"
MINT = "#4AE3BB"
TEAL = "#008675"
PAPER = "#F0F8F6"
MUTED = "#49636A"
SLATE = "#425D73"
PLUM = "#6851A3"
CORAL = "#B64053"
DEEP = "#00695D"
GRID = "#D5E6E2"
PALETTE = dict(ink=INK, mint=MINT, teal=TEAL, paper=PAPER, muted=MUTED,
               slate=SLATE, plum=PLUM, coral=CORAL, deep=DEEP, line=GRID)


def text(x, y, label, size=18, color=INK, bold=400, end=False):
    if color == TEAL:
        color = DEEP
    anchor = "end" if end else "start"
    return (f'<text x="{x}" y="{y}" fill="{color}" font-size="{size}" font-weight="{bold}" '
            f'text-anchor="{anchor}">{escape(str(label))}</text>')


def rect(x, y, w, h, color, radius=3):
    return f'<rect x="{x}" y="{y}" width="{w:.2f}" height="{h}" rx="{radius}" fill="{color}"/>'


def svg(title, desc, height, items, prefix=""):
    xml = "\n".join([
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1040 {height}" width="1040" height="{height}" '
        f'role="img" aria-labelledby="{prefix}title {prefix}description" font-family="Segoe UI, Arial, sans-serif">',
        f'<title id="{prefix}title">{escape(title)}</title><desc id="{prefix}description">{escape(desc)}</desc>',
        rect(0,0,1040,height,PAPER,16), *items, "</svg>", ""])
    root = ElementTree.fromstring(xml)
    if set(root.get("aria-labelledby").split()) != {node.get("id") for node in root if node.get("id")}:
        raise ValueError("invalid chart accessibility labels")
    return xml


EXAMPLE_USD = 2


def input_cost(tokens):
    return f"${tokens * EXAMPLE_USD / 1e6:,.2f}"


COLORS = {"Elasticsearch": TEAL, "Sock Shop": PLUM, "Android": CORAL}


def checkpoints(rows):
    report = read("volume.json")
    if (report["version"] != "0.1.0-dev.5" or report["reference"] != "0.14.0"
            or report["archives"] != FILES or report["step"] != STEP
            or report["limit"] != LIMIT or set(report["groups"]) != set(COLORS)):
        raise ValueError("unexpected volume inputs")
    for r in rows:
        points = report["groups"][r["name"]]
        if len(points) != POINTS:
            raise ValueError("missing checkpoint")
        prev = 0
        last = dict.fromkeys(ENC, (0, 0))
        for j, point in enumerate(points, 1):
            if not (0 <= point["source_bytes"] - j*STEP < LIMIT
                    and prev < point["requests"] <= r["requests"]):
                raise ValueError("checkpoint outside request boundary")
            prev = point["requests"]
            for enc in ENC:
                a, b = point["tokens"][enc]
                if not (last[enc][0] < a <= r["tokens"][enc]["source"]
                        and last[enc][1] < b <= r["tokens"][enc]["view"]):
                    raise ValueError("invalid cumulative token counts")
            last = point["tokens"]
    return report["groups"]


def marker(name, x, y):
    shapes = {"Elasticsearch": '<circle r="6"/>', "Sock Shop": '<rect x="-5.5" y="-5.5" width="11" height="11" rx="1"/>',
              "Android": '<path d="M0 -8 L8 0 0 8 -8 0Z"/>'}
    return (f'<g transform="translate({x:.2f} {y:.2f})" fill="{COLORS[name]}" '
            f'stroke="white" stroke-width="1.6">{shapes[name]}</g>')


def cost_chart(groups, enc):
    def saved(point):
        a, b = point["tokens"][enc]
        return (a-b)*EXAMPLE_USD/1e6

    title = "Input savings by log volume"
    p = [rect(32, 23, 10, 17, TEAL, 2), text(54, 39, "TLOG    /    ESTIMATED COST", 17, DEEP, 700),
         text(1008, 39, f"${EXAMPLE_USD} per 1M input tokens    ·    {enc}", 18, MUTED, 500, True),
         text(32, 86, title, 37, INK, 700), rect(26, 108, 988, 345, "#ffffff", 12)]
    peak = max(saved(q) for points in groups.values() for q in points)
    tick = max(1, math.ceil(peak/5/10)*10)
    for i in range(6):
        y = 390 - i*49
        p.extend([rect(110, y, 622, 1, GRID), text(93, y+6, f"${tick*i}", 17, MUTED, 500, True)])
    for i in range(7):
        x = 110 + 103*i
        p.append(text(x+6, 426, f"{i*100} MB" if i else "0", 16, MUTED, 500, True))
    endpoints = []
    for name, color in COLORS.items():
        pts = [(110, 390)] + [(110 + 618*q["source_bytes"]/(STEP*POINTS),
                               390 - 49*saved(q)/tick) for q in groups[name]]
        path = " ".join(f"{x:.2f},{y:.2f}" for x,y in pts)
        p.append(f'<polyline points="{path}" fill="none" stroke="{color}" stroke-width="4" stroke-linejoin="round"/>')
        for x, y in pts[4::4]:
            p.append(marker(name, x, y))
        endpoints.append((pts[-1][1], name, color, saved(groups[name][-1])))
    previous = 90
    for y, name, color, amount in sorted(endpoints):
        pos = round(max(y, previous+46), 2)
        previous = pos
        p.extend([text(753, pos+6, name, 18, color, 650),
                  text(992, pos+6, f"${amount:,.2f}", 20, color, 700, True)])
    p.append(text(34, 494, "Estimated savings at each checkpoint", 22, INK, 700))
    for i, label in enumerate(["100 MB", "300 MB", "600 MB", "Saved at 600 MB"]):
        p.append(text([405, 580, 755, 994][i], 536, label, 17, MUTED, 600, True))
    for i, (name, color) in enumerate(COLORS.items()):
        y = 574+i*44
        points = groups[name]
        p.extend([rect(32, y-27, 974, 1, GRID), marker(name, 45, y-7),
                  text(66, y, name, 19, INK, 600)])
        for x, j in zip([405, 580, 755], [4, 12, 24]):
            p.append(text(x, y, f"${saved(points[j-1]):,.2f}", 20, INK, 500, True))
        p.append(text(994, y, savings(*points[-1]["tokens"][enc]), 20, color, 700, True))
    p.append(text(34, 709, "Cumulative reads at 25 MB intervals, rounded up to the next complete request (up to 2 MiB).", 17, MUTED))
    desc = "Estimated USD saved on each collection at about 600 MB. " + ", ".join(
        f"{name} ${amount:,.2f}" for _, name, _, amount in endpoints)
    return svg(title, desc, 736, p)


def speed_chart(stream):
    size = stream["stats"]["input_bytes"]
    median = stream["elapsed_ns"]
    mb = size/MIB
    rate = mb*1e9/median
    title = f"{rate:.1f} MiB/s"
    p = [rect(0, 0, 1040, 116, INK, 14), rect(0, 90, 1040, 26, INK, 0),
         text(32, 36, "MEDIAN THROUGHPUT", 16, "#a6c6dc", 650),
         text(32, 88, title, 41, MINT, 700),
         text(1006, 45, f"Elasticsearch   /   {size/1e9:.2f} GB", 23, "#ffffff", 600, True),
         text(1006, 84, f"{stream['stats']['lines']:,} lines    ·    {median/1e9:.2f} s median", 21, "#c2d8e9", 500, True),
         text(34, 155, "Run", 17, MUTED, 600), text(138, 155, "Throughput", 17, MUTED, 600),
         text(1000, 155, "Elapsed", 17, MUTED, 600, True)]
    durations = [v["elapsed_ns"] for v in read("continuous.json")]
    maximum = mb*1e9/min(durations)
    for i, duration in enumerate(durations):
        y = 198+49*i
        value = mb*1e9/duration
        color = TEAL if duration == median else SLATE
        p.extend([text(35, y, f"0{i+1}", 20, INK, 600),
                  rect(138, y-21, 562, 25, GRID, 5),
                  rect(138, y-21, 562*value/maximum, 25, color, 5),
                  text(857, y, f"{value:.1f} MiB/s", 21, color, 650, True),
                  text(1000, y, f"{duration/1e9:.2f} s", 21, INK, 600, True)])
    p.append(text(34, 349, "One continuous Go call per run    /    Windows x64    /    Intel Core i5-13600KF    /    Go 1.27", 18, MUTED, 500))
    return svg(title, "Throughput from zero to the fastest trial. Teal marks the median run.", 378, p, "speed-")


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
        p += [text(50,y,r["name"],20,INK,600),rect(227,y-16,370,19,MINT),
              rect(227,y-16,370*view/src,19,SLATE),text(794,y,f"{view:,}",19,INK,500,True),
              text(984,y,savings(src,view),22,TEAL,700,True)]
    p += [rect(32,414,15,15,SLATE),text(57,428,"Retained",17,MUTED),
          rect(165,414,15,15,MINT),text(190,428,"Saved",17,MUTED),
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
        color = TEAL if i==2 else SLATE
        y=143+i*53
        p += [text(32,y,label,20,INK,600),rect(228,y-18,273*tokens/max(v[1] for v in entries),21,color),
              text(591,y,f"{tokens:,}",19,INK,600,True),rect(644,y-18,268*ns/max(v[2] for v in entries),21,color),
              text(1008,y,f"{ns:,.1f}",19,INK,600,True)]
    p.append(text(32,300,"Same events and complete delivery. An immediate flush after every event saved zero tokens.",18,MUTED))
    return svg(title,"Lower is better on both axes. Direct and staged produce the same output.",328,p)


def dashboard(rows, stream, cli, latency, costs, speed):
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
    data = dict(costCharts=costs, speedChart=speed, scale=rows, stream=stream, field=field, go=go, cli=cases(cli,"dataset","input"),
                lab=cases(groups["Synthetic lab"],"family","source"),
                latency=[dict(mib=v["history_mib"],idle=v["idle"]["p50_ms"],one=v["one"]["p50_ms"],
                              tail=v["one"]["p95_ms"],read=v["one"]["max_read"]) for v in latency["cases"]])
    template=(BASE / "tools/dashboard.html").read_text(encoding="utf8")
    logo = (BASE.parent / "docs/brand/tlog-on-dark.svg").read_text(encoding="utf8").strip()
    variables = ";".join(f"--{key}:{value}" for key, value in PALETTE.items())
    template = template.replace("__TLOG_LOGO__", logo).replace("__PALETTE__", variables)
    return template.replace("__TLOG_DATA__",json.dumps(data, separators=(",",":")).replace("<", "\\u003c"))


def render(rows, stream, cli, latency, check):
    groups = checkpoints(rows)
    costs = {enc: cost_chart(groups, enc) for enc in ENC}
    speed = speed_chart(stream)
    for name,content in (("charts/cost.svg",costs[O]), ("charts/speed.svg",speed), ("charts/volume.svg",volume_chart(rows)), ("charts/go.svg",go_chart()),
                         ("index.html",dashboard(rows,stream,cli,latency,costs,speed))):
        path = BASE / name
        if check:
            if not path.is_file() or path.read_text(encoding="utf8") != content:
                raise SystemExit(f"Stale benchmark figure: {name}")
        else:
            path.parent.mkdir(exist_ok=True)
            path.write_text(content, encoding="utf8", newline="\n")
