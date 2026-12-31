# Public log sources and append tests

Reviewed 2026-12-31. Use pinned sources and publish attributed aggregate results. The data keeps its own terms. The project license covers no third-party log corpus. An open download alone does not authorize republishing every line.

## AWS and LogChunks replay

| Input and credit | Data terms | Preparation and scope |
|---|---|---|
| Amazon Web Services, [sample web server logs](https://github.com/aws-samples/sample-webserver-logs-dataset/tree/e0114267b3b8c6c039196474c139afd394da24c8) | [MIT-0](https://github.com/aws-samples/sample-webserver-logs-dataset/blob/e0114267b3b8c6c039196474c139afd394da24c8/LICENSE) at the pinned project revision. The authors describe the data as synthetic. | Skip the 14-line setup text. Validate 10,000 action/document pairs. Replay all 20,000 payload lines in their original order. Never submit the embedded request. |
| Carolin Brandt, Annibale Panichella and Moritz Beller, [LogChunks 1.0.0](https://doi.org/10.5281/zenodo.3632351), 2020 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) on Zenodo | Read only `LogChunks/logs/**/*.log` in the archive. 797 Travis CI logs, 80 repositories, 29 main languages, 182,494,552 uncompressed bytes. Exclude participant data, system metadata, scripts and labels. Reserve failure annotations for future scoring. |

### Reproduce the check

Use Python 3.10+ from the project root. The verifier uses the standard library. Its opt-in online mode reads about 28 MB into memory. Both modes verify exact file sizes and pinned SHA-256 digests before parsing. No data is uploaded, executed or extracted to disk by this check.

```sh
python benchmarks/experiments/corpus/check.py --fetch
```

For offline use, put the [AWS text](https://raw.githubusercontent.com/aws-samples/sample-webserver-logs-dataset/e0114267b3b8c6c039196474c139afd394da24c8/synthetic-webserver-logs-10k.txt) under the name `aws-10k.txt` and [LogChunks.zip](https://zenodo.org/records/3632351/files/LogChunks.zip?download=1) in one external directory. Replace `DATA_DIR` with that directory.

```sh
python benchmarks/experiments/corpus/check.py --local DATA_DIR
```

| Local filename | Download bytes | SHA-256 |
|---|---:|---|
| aws-10k.txt | 3,874,166 | `ef16aaf6df03a035853df9a262edb5ece6954b8f742968c174178e7da3949229` |
| LogChunks.zip | 24,108,826 | `fa2e3d10fc700cfe06b92b286741666a6389b46548356da9f0679c0d89be7fa8` |

The [reference replay](../experiments/corpus/check.py) advances by 4,093 bytes per append, emits through the last complete LF, and releases the pending tail once on explicit finalization. It compares the digest of the resulting bytes with each source. Online and offline runs agreed on **798 reconstructed streams, 41,271 nonempty batches ending at LF and 3 sources with an unterminated tail**. Physical lines can split logical events. This is a reference for future tests. It does not exercise production cursors, durability, compression, throughput or model accuracy.

## Mixed-format replay and additional sources

The [large-log benchmark](scale.md) reads every byte of the selected log members across the first three measured families below. It overlaps the short replay. Both use the same original archives. No third-party payloads are included in the repository.

The [mixed-format replay](field.md) checks the complete Elasticsearch, RCAEval RE3-SS and ABRLog archive digests and reads 78 bounded windows. See the [SHA-256 pins](../tools/field.py) and [results](../data/field.json). These three records list [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Derived results contain counts and fingerprints only. The other entries below are metadata candidates. Pin each file and checksum before use. Treat overlapping projects as one family across development and holdout splits.

| Source and credit | Candidate data | Diagnostic use | Listed data terms |
|---|---|---|---|
| [LogDx-CI](https://github.com/eyuansu62/LogDx/tree/a55d03f6ce1890944afc2189797da61be923c367), Bowen Qin | Cases covered by [LICENSE-DATA](https://github.com/eyuansu62/LogDx/blob/a55d03f6ce1890944afc2189797da61be923c367/LICENSE-DATA) | CI failures with expected signals. Keep labels out of the compressor. | CC BY 4.0 for covered data, separate code license |
| [Elasticsearch Server JSON Logs v1](https://doi.org/10.5281/zenodo.10516227), Rui Wang and Devin Gibson | `elasticsearch.tar.gz`, 174 MB | Structured service logs, repeated fields, schema changes | CC BY 4.0 |
| [RCAEval v2](https://doi.org/10.5281/zenodo.14590730), Luan Pham | Start with `RE3-SS.zip`, 101.5 MB | Correlation and root cause. RE2 and RE3 include logs. RE1 has metrics only. | CC BY 4.0 |
| [ABRLog 1.0.0](https://doi.org/10.5281/zenodo.21892365), Ricardo Miranda Filho, João Alfredo Holanda Bessa Neto and Rosiane de Freitas | `ABRLog_Dataset.zip`, 145.2 MB | Android subsystems, mixed syntax and multiline records | CC BY 4.0 |
| [LO2v2](https://doi.org/10.5281/zenodo.18937117), Alexander Bakhtin et al. | `light-oauth2-logs.zip`, 2.9 GB | Sustained streaming and correlated service logs | CC BY 4.0 for data, Apache 2.0 for code |
| [Cloud-native telemetry v1](https://doi.org/10.5281/zenodo.22942816), José Pedro Santos Mendes | `ob_online_boutique_failure.zip`, 522.8 MB | Kubernetes events, logs and injected failures | CC BY 4.0 |
| [Charles University SIS v1](https://doi.org/10.5281/zenodo.3241445), Martin Maňásek and Petr Tůma | `sis-log.zpaq`, 3 GB | Long-lived access logs and resume cost | CC BY 4.0 |
| [OpenCitations HTTP access logs 1.0.0](https://doi.org/10.5281/zenodo.20289873), Petrella and Massari | January–April 2026, 3.6 GB compressed | CSV at scale, many distinct identifiers. Treat paths and request metadata as sensitive. | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |

## Publication checklist

- With each result, include the creator credit, dataset and version, source link or DOI, applicable license link, selected files and hashes, split, sampling seed, transformations and limitations. Preserve required notices and mark modifications under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Do not infer endorsement.
- Check upstream rights, personal information and secrets independently. Share aggregate statistics and original safe reproductions by default. Keep raw third-party materials separate from release artifacts, CI logs and model prompts.
- Keep [LogHub](https://github.com/logpai/loghub#license) outside the default redistributable suite pending dataset-specific review. Its maintainers describe research and academic use and warn that logs can contain unsanitized information.
- Keep public network access optional. Offline tests should use owned fixtures. A source change must fail verification until reviewed. Never silently accept a new checksum.
