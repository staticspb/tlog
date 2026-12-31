# Diagnostic tasks

Run `python benchmarks/evaluation/tasks.py ./tlog.exe` for a structural smoke check. Three synthetic inputs cover retry recovery, a success on a different request and a single exceptional HTTP status. A null model and empty attempt list are intentional. This check proves neither comprehension nor accuracy.

To evaluate a trusted, already configured offline model, add `--runner LOCAL_ADAPTER.py --model "revision and fixed settings"`. The adapter is a local Python program reading one UTF-8 prompt on stdin and returning one JSON answer on stdout. Use independent contexts and identical decoding settings. Never use a remote provider or real logs with this harness. The adapter receives no answer key. Run it in a separate isolated environment if it has access to tools.

The harness checks typed answers, charges the view legend and counts each prompt and response with o200k_base. It reports attempt latency, success, average tokens per attempt and total tokens per correct answer. A zero success count has undefined cost per correct answer. Results omit hidden reasoning, chat templates, provider overhead, tool use and retrieval. The initial fixed-order design is a smoke test. Repeated trials, counterbalanced ordering and independent task selection are needed for reliable quality claims.
