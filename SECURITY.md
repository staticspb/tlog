# Security

For suspected data loss, unsafe terminal output, resource exhaustion or other security issues, contact the maintainer privately. Use private vulnerability reporting if enabled. Do not post sensitive reproductions to public issues. Supply the version, platform, impact and a minimal synthetic input. This is an unreleased preview without a support window or response-time commitment.

The CLI runs locally. Compression is not redaction. Treat raw files, archived bytes, output from show and text for a model as untrusted. Keep checkpoints private. Bound the decoded size with `--limit`. Avoid untrusted writers modifying inputs during use. Output paths must be new and placed in trusted directories.
