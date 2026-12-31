"""Compare three representations on one synthetic HTTP schema. No real logs."""
import hashlib
import json
from importlib.metadata import version

import tiktoken

TEMPLATE = (
    '{"time":"2026-01-01T00:00:@time@Z","service":"gateway",'
    '"method":"GET","path":"/orders","status":@status@,'
    '"duration_ms":@duration@,"request_id":"@id@"}'
)
HEADER = (
    "Ordered rows: time status duration id. Substitute fields literally for "
    "@name@ in the template. Append LF after each event.\n" + TEMPLATE + "\n"
)
EXTERNAL = "ID column uses 1-based aliases. Original IDs are stored separately.\n"
INLINE = "ID column indexes the following list from 1. Rows start after END.\n"


def render(row):
    line = TEMPLATE
    for key, value in zip(("time", "status", "duration", "id"), row, strict=True):
        line = line.replace(f"@{key}@", value)
    return line + "\n"


def case(count, unique):
    ids = [hashlib.sha256(f"probe-{i}".encode()).hexdigest()[:32] for i in range(unique)]
    assert len(set(ids)) == unique
    rows = []
    for i in range(count):
        # Three passes use the same IDs, with increasing timestamps.
        time = f"{i // 1000:02d}.{i % 1000:03d}"
        status = "504" if i % 1000 in range(49, 1000, 100) else "200"
        rows.append([time, status, str(10 + (i * 79) % 491), ids[i % unique]])
    raw = "".join(map(render, rows))
    assert sum(json.loads(line)["status"] == 504 for line in raw.splitlines()) == 10 * (count // 1000)
    full = HEADER + "".join(" ".join(row) + "\n" for row in rows)
    aliases = "".join(" ".join(row[:3] + [str(i % unique + 1)]) + "\n"
                      for i, row in enumerate(rows))
    embedded = HEADER + INLINE + "\n".join(ids) + "\nEND\n" + aliases
    external = HEADER + EXTERNAL + aliases
    assert "".join(render(s.split()) for s in full.removeprefix(HEADER).splitlines()) == raw
    table, body = embedded.removeprefix(HEADER + INLINE).split("\nEND\n")
    for mapping, data in ((table.splitlines(), body), (ids, external.removeprefix(HEADER + EXTERNAL))):
        restored = []
        for s in data.splitlines():
            *values, index = s.split()
            restored.append(render([*values, mapping[int(index) - 1]]))
        assert "".join(restored) == raw
    return {"jsonl": raw, "schema": full, "inline_ids": embedded, "external_ids": external}


def main():
    results = {}
    for name in ("o200k_base", "cl100k_base"):
        enc = tiktoken.get_encoding(name)
        results[name] = {
            f"{n}_events_{u}_ids": {
                key: len(enc.encode_ordinary(value)) for key, value in case(n, u).items()
            } for n, u in ((1, 1), (1000, 1000), (3000, 1000))
        }
    print(json.dumps({"tiktoken": version("tiktoken"), "tokens": results}, indent=2))


if __name__ == "__main__":
    main()
