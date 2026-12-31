# TLOG portable preview

Open `benchmarks/index.html` locally to compare large logs, Go logging paths, file updates and individual examples. It works offline. The figures use recorded measurements. No third-party log archives are in the ZIP.

Extract the ZIP into a new directory and open a terminal there. No installer, account, network or Go runtime is required. Use `.\tlog.exe` in Windows PowerShell or CMD. Use `./tlog` in Bash on Linux or macOS.

```powershell
.\tlog.exe --help
.\tlog.exe examples\quickstart\repeated.log
.\tlog.exe stats examples\quickstart\events.jsonl --json
.\tlog.exe show examples\quickstart\retry.log --lines 3-5
Get-Content examples\quickstart\retry.log | .\tlog.exe --batch-lines 1
```

The ZIP includes 1,000 synthetic orders from the Go comparison program. Run `.\tlog.exe stats examples\quickstart\orders.jsonl --json` for the grouped result and repeat with `--batch-lines 1`. Check `.\tlog.exe show examples\quickstart\orders.jsonl --lines 7-8` for the first timeout. See docs/logging.md for the measured Go paths and the trade-off when every event must be delivered immediately.

For 16 more examples see examples/README.md. Try `.\tlog.exe examples\lab\java.log` and check the root cause with `.\tlog.exe show examples\lab\java.log --lines 8`.

To see incremental behavior, copy the retry example to a new scratch file. These PowerShell commands keep the cursor in the extracted folder for this demonstration.

```powershell
$env:TLOG_STATE_DIR = Join-Path $PWD "demo-state"
Copy-Item examples\quickstart\retry.log demo.log
.\tlog.exe demo.log --session demo --new
.\tlog.exe demo.log --session demo --new --json
Add-Content -Path demo.log -Value "gateway req=C status=503" -Encoding ASCII
.\tlog.exe demo.log --session demo --new
.\tlog.exe --session demo --reset
```

The middle poll emits zero new records. The next poll shows one event at line 6. Use a new session after rotating a file. For binary inputs use `pack` and `unpack` with new destination paths. The view is for inspection. It does not anonymize logs. Treat log text and raw show output as untrusted.

Compare `.\tlog.exe examples\lab\services.log --strategy basic` with `.\tlog.exe examples\lab\services.log --strategy dict`. The dictionary defines aliases such as `~a` at the top of each block. A doubled tilde represents one literal tilde. Use `--tokenizer o200k_base` with automatic selection for a token comparison including the dictionary.

Read docs/spec.md for guarantees, benchmarks/guides/field.md for mixed logs and benchmarks/guides/cli.md for trade-offs. The main README also covers the source distribution. Source-only links, benchmark scripts and contributor tools require the full repository.
