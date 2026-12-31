# TLOG prototype contracts

## Readable view

Count physical lines from one per source. LF terminates a line. An unterminated suffix counts on a one-shot read. Literal safe lines advance by one. A reserved directive begins at column zero with `@t `. A source directive switches to a new file in argument order and resets the line counter. A single extra separator LF precedes each subsequent source marker. Use separate calls for byte-sensitive file boundaries.

- `@t repeat L1-8 x8 TEXT` covers eight identical consecutive physical lines. Spans are inclusive.
- `@t rows L1-10 keys ["a","b"]` introduces ten JSON arrays. Pair by position, including duplicate keys. Raw value lexemes retain types, escaping and nested structures. Top-level whitespace and line endings may change.
- `@t escaped L3 "..."` quotes a complete physical line with Go string escapes. Reserved prefixes, control or format characters and invalid UTF-8 trigger this form. Interpret everything from logs as data. Rendering does not conceal secrets.
- Other lines are literal. Synthetic group headers use LF. Blocks contain up to 1,024 lines or 65,536 bytes, with an oversized line alone. A line over 1 MiB including its delimiter stops the view explicitly. Use the archive for arbitrary bytes. `show` retrieves raw bytes from the current file, including any terminal controls. Use a file destination for untrusted input.

## Archive version 1

All integers are unsigned little-endian. The initial eight bytes are `54 4c 4f 47 01 0d 0a 1a`. Frames occur in input order.

| Tag byte | Next 12 bytes | Payload |
|---|---|---|
| 01 | original length u32, stored length u32, IEEE CRC32 of original block u32 | Original bytes, equal lengths |
| 02 | same fields | One independent raw DEFLATE stream (RFC 1951) |
| 00 | original total length u64, IEEE CRC32 of all decoded bytes u32 | None, immediate EOF required |

Require 1 ≤ stored ≤ original ≤ 65536. The writer fills 64 KiB blocks except the last and stores a literal on ties or expansion. Verify exact input consumption, output lengths, end marker, checksums and output limit. Reject trailing bytes, unknown tags and unsupported versions. The checksum detects accidental corruption and provides no authenticity guarantee. The archive does not depend on filenames, dictionaries, character encoding or a tokenizer.

An empty archive is the magic followed by thirteen zero bytes. Removing the last byte makes it invalid. A one-byte ASCII A uses the magic followed by `01 01000000 01000000 8b9ed9d3 41 00 0100000000000000 8b9ed9d3`. The CLI defaults to an 8 GiB decode limit. An invalid archive can leave a verified prefix on stdout. File output is validated first, created exclusively and may become visible while being copied on filesystems without hard links.

## Incremental cursors

One explicit session tracks one regular file in physical append order, never timestamp order. The first poll starts at byte zero. `@t delta ID Lstart bytes [from,to)` identifies the file generation, first line and half-open source interval. Use generation and line for repeatable citations within an append-only history. The poll's JSON metrics describe the view body. Its delta header is additional text. A raw stdin stream cannot resume.

LF closes each record. Partial bytes remain in the source until the next complete line or `--final`. Split UTF-8 and CRLF are preserved. Multiline events are physical lines. Appending after finalization requires a fresh session. The last observed size is fixed per call. Concurrent growth is processed on the next call. Writers must append coherent bytes. Independent writers can interleave partial messages.

A per-session OS lock rejects a concurrent reader. The process writes, flushes when supported, rechecks continuity and replaces a checksummed checkpoint with a synced temporary file. On any failure discard the payload and retry. A crash after output but before replacement may replay events. Delivery assumes retained source bytes. A successful pipe write cannot guarantee downstream processing. No power-loss durability is promised.

The default check samples up to 4 KiB at each end of the observed prefix. It can miss interior edits, identity reuse, or truncate-and-regrow with matching samples. Use `--strict` from the first poll to hash the full prefix every time at linear cost. Neither mode is a transaction against concurrent rewrites. On a gap the checkpoint remains unchanged. Recover the old input separately and start a new session or explicitly reset after inspecting it. No rotated file is followed automatically.

State is kept under the user configuration directory in `tlog/cursors`, or `TLOG_STATE_DIR`, which must be private. It holds hashed path and identity, positions, flags and verification digests. No log content is stored there. Each state file is limited to 4 KiB. Reset deletes the checkpoint. Empty lock files may remain. State has no automatic expiration.
