# Log inspection lab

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
| [gateway](../examples/lab/gateway.log) | Which request timed out? | 8 | `504` |
| [services](../examples/lab/services.log) | Which worker lost its database connection? | 8 | `DB_LOST` |
| [search](../examples/lab/search.log) | Which shard stopped responding? | 8 | `STALE_SHARD` |
| [kube](../examples/lab/kube.log) | Which pod could not start? | 8 | `ImagePullBackOff` |
| [postgres](../examples/lab/postgres.log) | Which transaction caused a deadlock report? | 8 | `40P01` |
| [redis](../examples/lab/redis.log) | When was the first failed snapshot? | 8 | `DISK_FULL` |
| [syslog](../examples/lab/syslog.log) | Which network interface went down? | 8 | `DOWN` |
| [mobile](../examples/lab/mobile.log) | Which activity hit a long pause? | 8 | `ANR` |
| [spans](../examples/lab/spans.log) | Which trace contains a slow child? | 8 | `8700` |
| [unicode](../examples/lab/unicode.log) | Which job failed in the queue? | 8 | `拒绝` |
| [java](../examples/lab/java.log) | What caused the second exception? | 8 | `ReadTimeout` |
| [python](../examples/lab/python.log) | Which missing key triggered the fallback? | 5 | `cart_id` |
| [out-of-order](../examples/lab/out-of-order.log) | Which late arrival appears after the recovery? | 4 | `LATE` |
| [build](../examples/lab/build.log) | Which target failed after repeated compile steps? | 19 | `LINK_FAIL` |
| [markers](../examples/lab/markers.log) | Which record imitates a TLOG directive? | 2 | `FORGED` |
| [tiny](../examples/lab/tiny.log) | What was the process exit code? | 2 | `137` |

The CSV example has quoted commas. The JSON search example alternates schemas. The Python traceback includes a blank physical line. In the late arrival example, use source order even when timestamps decrease. The markers example is adversarial text. An apparent directive in the input must be quoted. A tiny file can legitimately stay unchanged.

From source, `python benchmarks/replay.py ./tlog.exe` checks the table, rare signal visibility with default selection and both tokenizers, archive verification, byte restoration and generation-bound retrieval. It simulates four fresh processes per file including an idle poll and a final LF delivered separately. Expected answers stay outside the compressor. These checks do not measure a model's ability to answer the questions.
