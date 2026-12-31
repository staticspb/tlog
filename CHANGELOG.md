# Changelog

## Unreleased · 0.1.0-dev.2

- Added configurable batches for open pipes and fixed raw retrieval of unterminated lines exactly filling the read buffer.

- Added block-local aliases for repeated ANSI sequences and unambiguous byte escaping.
- Corrected token counts across indented blank lines and verified two encodings on 50 inputs.
- Added paired measurements against the previous preview on 42 CI projects.

## 0.1.0-dev

- Introduced the Go library, local CLI, readable log views and version 1 archives.
- Added resume checkpoints, source lookup, explicit finalization and gap reporting.
- Added direct structured logging and offline token comparisons for two encodings.
- Added local measurement procedures for synthetic and public inputs.
