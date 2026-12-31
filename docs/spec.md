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

## Structured logging

`NewHandler` accepts ordered `slog.Record` values, retains duplicate names and nested groups, and creates columns before rendering. Equivalent native events are defined by ordered JSON values. The handler formats time as JSON time, level as text, durations as nanoseconds, and errors as strings unless they implement custom JSON encoding. Time is omitted if zero. Preserve request and trace IDs as explicit attributes. Native records have no original byte spelling. Supply valid UTF-8 and JSON-compatible bounded values. Custom marshalers are trusted application code.

The handler can represent constant fields as singleton objects in the ordered key vector, just like the file reader. A varying column stays in every row, including nulls. Short scalar fields carry their boundaries from encoding. Nested and longer values can use the general column scanner. Reuse ends at the batch boundary. No dictionary state is required from earlier deliveries. See the [direct logging comparison](logging.md).

All levels are enabled. Context cancellation does not discard log events. Derived handlers share a mutex and a synchronous writer, in lock acquisition order. Slow output blocks producers. A record over 1 MiB, an unsupported value or a write failure makes the first error sticky. Check `Flush` and `Close` because slog.Logger ignores Handle errors. Use the direct Handle API when the caller needs per-record errors. The destination must not re-enter this handler.

Up to 1,024 events or 64 KiB of JSON-equivalent text may be buffered before a flush. Larger individual records are flushed alone. Process failure can lose pending events. Close before shutdown. Output is a readable view and provides no audit durability. The underlying writer is never closed by the handler.

## Automatic view strategies

The view may describe repeated multi-line blocks with `@t cycle Lstart-end xN next P lines` followed by exactly P literal lines, in order, repeated N times. A `@t prefix Lstart-end "prefix"` line introduces one suffix per physical line. Prepend the unquoted prefix to every suffix, including empty ones. Neither transformation sorts occurrences.

For `@t rows Lstart-end keys (objects fixed) [...]`, a singleton object supplies a key and constant value at that position in every event. A string supplies a key consuming the next array value. Rows with identical names preserve separate positions. The schema applies only to the stated range.

An optional `@t controls Lstart-end ~=ESC ^=CR` legend assigns two single-byte aliases absent from the original block. The actual characters may vary. After resolving structure, translate these characters in literal log bodies, including decoded prefixes and suffixes, to ESC and embedded CR. Exclude control syntax and individually escaped records. Never execute reconstructed terminal controls. The legend is scoped by source line span.

Automatic selection considers short periods (up to eight), prefixes, repeated runs and JSON columns. The byte heuristic is local. Explicit token scoring compares a complete block candidate with safe literal output and keeps the literal on ties. Safety escaping and multi-source or session metadata can increase total tokens relative to untrusted raw input.

## Local text dictionaries

`@t dict Lstart-end N` introduces N definition lines followed by exactly end minus start plus one source lines. A definition has a unique alias such as `~a`, one space, a Go double-quoted string and LF. Alias letters are ASCII a–z then A–Z. Decode the body in one left-to-right pass. A doubled tilde means one literal tilde. Replace an alias with its unquoted definition without expanding that definition further. Keep all other bytes including LF, CRLF and an unterminated tail. Reject duplicate definitions, undefined aliases and truncated blocks. Discard the mapping after the span. The body has no nested directives and may require expansion before parsing JSON or CSV.

The encoder considers safe blocks of at least three lines. On a line with three or more commas the spans between commas are candidates, even inside quoted strings. Otherwise use spans between ASCII digits. This is a byte partition and assumes no schema. Consider spans of 12–512 bytes. On digit-partitioned lines also admit 7–11 byte spans immediately before a digit if they occur at least five times. Store at most the first 512 distinct candidates before applying frequency thresholds. Skip whitespace-only definitions when ranking. Rank repeats by estimated byte savings with lexical ties, assign at most 52 aliases, and reject a result that fails to shrink the block in bytes. Quoting, doubled tildes and definitions all count. The exact scorer additionally requires a strict token improvement against both safe text and the existing grouped candidate.

`--strategy dict` isolates this candidate. `basic` keeps the previous automatic grouping, including ANSI handling, with no dictionary search. Automatic dictionary search starts at 512 bytes for ungrouped safe blocks. It also considers safe blocks of the same minimum size with multiple JSON tables or a table plus literal lines. With a token counter it additionally checks remaining literal lines alongside other grouping strategies. Each candidate competes against the whole grouped block, including headers. Stats include `dict_blocks`. Like ANSI bodies, dictionary body lines count as one literal line each in `literal_lines`.

## Terminal blocks

`@t ansi Lstart-end ~E=ESC ~R=CR ~B=BS ~~=~ ~xHH=byte` introduces exactly the indicated number of literal physical lines. Additional space-separated mappings such as `~a=ESC[32m` define two-character aliases for repeated control sequences. Keys are ASCII lowercase letters except x. The dictionary resets after the block. No other directives appear in the body.

Read the body once from left to right. Translate a doubled tilde to one tilde, ~E to byte 27, ~R to 13, ~B to 8 and ~xHH to one byte specified by two hex digits. For a dynamic alias substitute byte 27 followed by the characters after ESC in the definition. Treat other bytes and original LF or CRLF delimiters literally. Do not expand the resulting text again. Reject unknown, incomplete or duplicate codes. Never replay reconstructed control bytes directly to a terminal.

The encoder counts at most 128 distinct CSI sequences per block, each up to 32 bytes. It ranks by estimated byte savings with a lexical tie-break and defines up to 25 aliases. Unrecognized escapes use literal byte codes. The candidate is compared as a whole with its complete legend. In automatic mode the simpler control legend and other grouping strategies remain eligible. JSON stats report selected `ansi_blocks` separately from simple `control_tables`. Neither type removes error text or changes line order.

## Live delivery

The view flushes a block at `--batch-lines N` complete lines (1–1,024), the byte limit or EOF, whichever occurs first. The default is 1,024. For a single-line batch the writer receives each complete line without waiting for another read. A split delimiter or UTF-8 sequence stays pending until LF or EOF. A buffered writer supplied by a Go client may require an explicit client flush. The CLI writes directly to stdout. An upstream application or shell can still buffer data independently.

Batch boundaries can affect compression and per-block token choices. Line numbers remain absolute. Stats records `batch_lines`. A session continues to checkpoint only after successful delivery of the entire snapshot. `show` returns physical bytes independently of batching, including a final line without LF.
