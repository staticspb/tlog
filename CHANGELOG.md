# Changelog

## Unreleased · 0.1.0-dev.5

- Compare block dictionaries with short JSON tables across interleaved schemas. Include frequently repeated short phrases before numbers and skip whitespace-only aliases.
- Reuse row storage, ordered JSON vectors and the output buffer across blocks within a View call. Scan printable ASCII in eight-byte groups with the same control and Unicode fallback.
- Keep the archive format, cursor protocol and dictionary syntax unchanged. Generated views and token counts can differ from dev.4.

## 0.1.0-dev.4

- Grouped runnable examples under examples and separated benchmark tools, data, baselines and guides. Quickstart logs now live in examples/quickstart.
- Added the complete large-log comparison, a continuous Elasticsearch run, a literal cursor baseline and offline charts.

- Share constant fields in native Go log batches, reuse scalar storage and handle simple groups without the full fallback. The archive format is unchanged.
- Compare JSON, staged conversion and direct delivery on identical typed events with complete flush timing, byte and token counts, allocation metrics and event reconstruction.
- Include a deterministic orders fixture and the logging guide in portable archives.

## 0.1.0-dev.3

- Added block-local dictionaries for repeated text across mixed formats. Use `basic` to keep dev.2 grouping or `dict` to try only this candidate.
- Added 16 offline examples with evidence checks across restarts and partial appends.
- Measured 78 public windows, including direct comparisons of incremental delivery. Refreshed the 50-input regression suite.

## 0.1.0-dev.2

- Added configurable batches for open pipes and fixed raw retrieval of unterminated lines exactly filling the read buffer.

- Added block-local aliases for repeated ANSI sequences and unambiguous byte escaping.
- Corrected token counts across indented blank lines and verified two encodings on 50 inputs.
- Added paired measurements against the previous preview on 42 CI projects.

## 0.1.0-dev

- Introduced the Go library, local CLI, readable log views and version 1 archives.
- Added resume checkpoints, source lookup, explicit finalization and gap reporting.
- Added direct structured logging and offline token comparisons for two encodings.
- Added local measurement procedures for synthetic and public inputs.
