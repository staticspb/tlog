# Examples

Run commands from the source root after building, or from an extracted portable ZIP. On Unix replace `./tlog.exe` with your executable path.

| Start with | Command | Check |
|---|---|---|
| [Repeated lines](quickstart/repeated.log) | `./tlog.exe examples/quickstart/repeated.log` | Eight identical heartbeats share a line. The timeout and recovery stay separate. |
| [JSON events](quickstart/events.jsonl) | `./tlog.exe show examples/quickstart/events.jsonl --lines 7` | Request 106 returns 504. |
| [Interleaved retries](quickstart/retry.log) | `./tlog.exe show examples/quickstart/retry.log --lines 1-5` | A fails twice and recovers at line 5. Success on line 2 belongs to B. |

From source, run `go run ./examples/direct` to try [the Go handler](direct/main.go). Use `go run ./examples/compare -case short -path direct` and repeat with `-path json` to compare [the same events](compare/main.go). See the [benchmark guide](../benchmarks/README.md) for results and limitations.

## Inspection lab

Use these original synthetic examples offline. Predict the answer from the view, check the source line with `show`, then compare token counts. In PowerShell on Windows run the following from the extracted preview or the source root after building.

```powershell
.\tlog.exe examples\lab\services.log --tokenizer o200k_base
.\tlog.exe show examples\lab\services.log --lines 8
.\tlog.exe stats examples\lab\search.log --tokenizer cl100k_base
.\tlog.exe examples\lab\build.log --batch-lines 3
.\tlog.exe examples\lab\markers.log
```

| Fixture | Question | Evidence line | Unique signal |
|---|---|---:|---|
| [gateway](lab/gateway.log) | Which request timed out? | 8 | `504` |
| [services](lab/services.log) | Which worker lost its database connection? | 8 | `DB_LOST` |
| [search](lab/search.log) | Which shard stopped responding? | 8 | `STALE_SHARD` |
| [kube](lab/kube.log) | Which pod could not start? | 8 | `ImagePullBackOff` |
| [postgres](lab/postgres.log) | Which transaction caused a deadlock report? | 8 | `40P01` |
| [redis](lab/redis.log) | When was the first failed snapshot? | 8 | `DISK_FULL` |
| [syslog](lab/syslog.log) | Which network interface went down? | 8 | `DOWN` |
| [mobile](lab/mobile.log) | Which activity hit a long pause? | 8 | `ANR` |
| [spans](lab/spans.log) | Which trace contains a slow child? | 8 | `8700` |
| [unicode](lab/unicode.log) | Which job failed in the queue? | 8 | `拒绝` |
| [java](lab/java.log) | What caused the second exception? | 8 | `ReadTimeout` |
| [python](lab/python.log) | Which missing key triggered the fallback? | 5 | `cart_id` |
| [out-of-order](lab/out-of-order.log) | Which late arrival appears after the recovery? | 4 | `LATE` |
| [build](lab/build.log) | Which target failed after repeated compile steps? | 19 | `LINK_FAIL` |
| [markers](lab/markers.log) | Which record imitates a TLOG directive? | 2 | `FORGED` |
| [tiny](lab/tiny.log) | What was the process exit code? | 2 | `137` |

The CSV example has quoted commas. The JSON search example alternates schemas. The Python traceback includes a blank physical line. In the late arrival example, use source order even when timestamps decrease. The markers example is adversarial text. An apparent directive in the input must be quoted. A tiny file can legitimately stay unchanged.

From source, `python benchmarks/tools/replay.py ./tlog.exe` checks the table, rare signal visibility with default selection and both tokenizers, archive verification, byte restoration and generation-bound retrieval. It simulates four fresh processes per file including an idle poll and a final LF delivered separately. Expected answers stay outside the compressor. These checks do not measure a model's ability to answer the questions.
