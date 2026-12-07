# Export tail latency — 2026-11-28

The hosted Linux run reported export p95 of 21.58 ms versus a 19.33 ms
baseline, despite a lower median. These experiments investigate that tail;
they do not reproduce or establish the cause of the hosted regression.

**Decision: retain the existing production writer.** Neither experiment meets
the cross-platform stability-first acceptance criteria. The Linux follow-up
shows lower p95 with the prepared INSERT in four pairs, but parallel throughput
changes direction between pairs and Windows results remain inconclusive. WAL,
synchronous mode, admission, batching and durable commit acknowledgment remain
unchanged. The experimental prepared-statement implementation was removed from
production source after measurement.

## Write-stage experiment

[Raw observations](2026-11-28-wal-tail.json) include all exports, stage durations,
WAL file sizes, SQLite/Go versions and integrity checks. Each fresh disposable
database receives 32 warmups and 512 measured exports of 128 spans/64 traces.
The manual storage path excludes HTTP, normalization and admission. It separates
begin/capacity, insertion and commit; it does not use the experimental cache.

The order is default / disabled / disabled / default. Both variants retain
`synchronous=2` (FULL); only the diagnostic databases change
`wal_autocheckpoint` from 1000 to 0.

| Run | Auto-checkpoint | Total p95 | Commit p95 | Maximum WAL |
| --- | ---: | ---: | ---: | ---: |
| 1 | 1000 pages | 42.06 ms | 21.80 ms | 4.27 MiB |
| 2 | disabled | 41.71 ms | 10.05 ms | 190.88 MiB |
| 3 | disabled | 34.67 ms | 8.52 ms | 190.88 MiB |
| 4 | 1000 pages | 36.34 ms | 18.97 ms | 4.27 MiB |

Commit p95 falls when automatic checkpoints are disabled, but total p95 does
not fall consistently and commit outliers still reach 228–251 ms. WAL growth
is substantial. A smaller commit percentile alone is insufficient evidence for
changing checkpoint policy. Stage percentiles cannot be added together.

SQLite documents that automatic checkpoints may run in the committing thread.
File-size observations here are indirect: a decrease indicates WAL reuse or
truncation, not a direct observation of checkpoint execution. See the
[SQLite WAL performance documentation](https://www.sqlite.org/wal.html#performance_considerations).
Each variant verifies duplicate handling, reopened span/trace/projection counts
and database integrity. Reopening after graceful close does not test crash recovery.

## Prepared INSERT experiment

[Paired observations and candidate source](2026-11-28-prepared-insert.json)
retain binary/fixture/harness hashes, each round, and the exact removed candidate.
The candidate prepared one full 128-span INSERT before acquiring the sole writer
connection, reused it inside transactions, and retained the original partial-chunk
path. There was no unbounded query cache or durability change.

The existing native harness ran three alternating pairs, with a fresh process
and database per sample, 128 sequential exports, 16 new-connection exports,
128 exports across four clients, and 100 requests per query route. Sequential
timings include initial preparation; there is no explicit ingest warmup. No
builds, tests or other benchmark ran concurrently. Inherited `GEKO_*` variables
were cleared in the measurement process. The host was Windows/amd64, 12 logical CPUs.

| Pair/order | Original export p95 | Candidate export p95 | Original median | Candidate median |
| --- | ---: | ---: | ---: | ---: |
| 1: original → candidate | 89.19 ms | 60.64 ms | 44.53 ms | 39.02 ms |
| 2: candidate → original | 47.12 ms | 83.27 ms | 28.24 ms | 46.18 ms |
| 3: original → candidate | 55.23 ms | 57.95 ms | 28.85 ms | 26.62 ms |

Across-round p95 medians were 55.23/60.64 ms (original/candidate), with
four-client throughput medians of 4,753/4,625 spans/s and zero 503 refusals.
Direction changes between pairs and memory observations also vary substantially
between rounds. These exploratory samples establish neither a reliable gain nor
a statistically significant regression. The cache is therefore not adopted.

## Reproduce and next decision

```powershell
$env:GEKO_TAIL_MEASURE_OUT = "bin/tail-windows.json"
$env:GEKO_TAIL_MEASURE_VARIANTS = "default,disabled,disabled,default"
go test ./internal/storage/sqlite -run '^TestTailLatencyMeasurement$' -count=1 -v
Remove-Item Env:GEKO_TAIL_MEASURE_OUT,Env:GEKO_TAIL_MEASURE_VARIANTS
```

This diagnostic is skipped during ordinary tests. It only changes disposable
test databases and makes no production configuration changes. Run it alone.
The native pair used `scripts/bench-paired.py --rounds 3 --batches 128` with
separate original/candidate binaries; the candidate source is retained in JSON
for reconstruction, rather than shipping an unsupported optimization.

The Linux engine was unavailable during the initial Windows investigation. It
was subsequently started for the follow-up below. These Docker Desktop results
still do not reproduce the hosted Linux runner. Do not replace the hosted
baseline or raise ingest concurrency to hide queue latency based on them.

## Linux follow-up

[Linux paired observations](2026-11-28-prepared-insert-linux.json) retain all
eight rounds, source/fixture/harness/binary hashes and environment details.
Original and candidate sources were reconstructed in disposable copies; no
production files were patched. Both binaries used Go 1.26.11, the same Alpine
image and a container limited to four CPUs and 3 GiB. Source/module preparation
and compilation completed before measurement. Databases and executable copies
were on the temporary Linux filesystem, not the Windows bind mount.

Four pairs alternate original/candidate order. Each sample has 512 sequential
exports (no explicit ingest warmup), 16 new-connection exports, 128 exports on
four clients, then 100 requests per query route. This is more sequential work
than the Windows experiment: compare variants within Linux, not absolute
Windows/Linux latencies. Other existing containers remained running. No build,
test or package installation ran concurrently with the benchmark, but this was
not an idle dedicated host or a GitHub-hosted run.

Packaging limitation: the disposable source-copy filter initially omitted
`.mjs` assets in both variants. The HTTP/API harness does not execute JavaScript,
so these observations measure server/storage behavior, not working browser asset
delivery or release packages. A subsequent web race test detected the missing
`workspace.mjs`; complete tracked assets were restored before the CLI/web
verification rerun. This limitation further restricts extrapolation to shipped
binaries. No optimization is adopted from these exploratory measurements.

| Pair/order | Original p95 | Candidate p95 | Original parallel spans/s | Candidate parallel spans/s |
| --- | ---: | ---: | ---: | ---: |
| 1: original → candidate | 61.18 ms | 58.85 ms | 4,406 | 6,665 |
| 2: candidate → original | 58.47 ms | 53.93 ms | 3,658 | 5,157 |
| 3: original → candidate | 65.18 ms | 53.45 ms | 6,460 | 5,335 |
| 4: candidate → original | 58.95 ms | 50.75 ms | 6,448 | 4,397 |

Across-round medians are 60.06 → 53.69 ms for p95 (about 10.6% lower),
36.28 → 32.56 ms for median latency, and 5,427 → 5,246 spans/s for parallel
throughput (about 3.3% lower). There are zero 503 refusals in all eight samples.
The reported stored-span workload is 83,968 per sample; the native harness
derives that count from accepted exports, rather than independently recounting
every persisted span. Post-ingest resident-memory medians are 37.05/36.80 MiB.

The Linux p95 direction is encouraging, but parallel rates rise in two pairs
and fall in two, with substantial spread. Together with the inconsistent Windows
experiment, this does not justify replacing the existing writer for a
stability-first iteration. No statistically significant cross-platform gain is
claimed and no production cache is enabled.

Linux candidate correctness tests for duplicate handling, transaction failure,
capacity failure and shared-write fallback passed before benchmark execution.

### Linux write stages

The [Linux stage observations](2026-11-28-wal-tail-linux.json) use the same
32-warmup/512-measured storage fixture and default/disabled/disabled/default
order as Windows. They ran after the native comparison and before race testing,
with `GOMAXPROCS=4` and FULL synchronous mode in every run.

| Run | Auto-checkpoint | Total p95 | Commit p95 | Maximum WAL |
| --- | ---: | ---: | ---: | ---: |
| 1 | 1000 pages | 49.79 ms | 19.66 ms | 4.27 MiB |
| 2 | disabled | 30.32 ms | 9.71 ms | 190.88 MiB |
| 3 | disabled | 43.70 ms | 11.40 ms | 190.88 MiB |
| 4 | 1000 pages | 35.96 ms | 17.62 ms | 4.27 MiB |

Commit p95 is lower without automatic checkpoints, but total distributions
overlap and the uncheckpointed WAL grows substantially. This does not meet the
bounded-WAL acceptance condition. All four runs passed integrity, duplicate and
reopened-count checks: 69,632 spans and 34,816 traces, with matching service
projection totals. This remains a graceful-close check, not crash testing.

### Verification outcome

Windows full Go tests, `go vet`, `go mod tidy -diff` and staticcheck passed in
the initial investigation. Linux candidate correctness tests and the four-run
stage diagnostic passed. The Linux full race attempt
(`CGO_ENABLED=1 go test -race ./... -count=1 -timeout=8m`) exited 1: every
package except web passed, and web detected the missing disposable-copy asset.
After restoring complete tracked assets, the asset-affected CLI and web packages
passed `CGO_ENABLED=1 go test -race ./cmd/geko ./web -count=1 -timeout=8m`
(96.237 s / 73.196 s). This provides combined package coverage, not a clean
single full-suite pass. The Linux paired JSON preserves both command outcomes
and their output. No browser automation or hosted workflow was run.

For this iteration, the existing writer is the stability-first accepted
implementation. The [roadmap acceptance boundary](../roadmap.md#stability-first-acceptance-boundary)
defines when a future candidate may replace it. No absolute latency promise or
new CI threshold is introduced; inconsistent measurements are a reason to stop
and retain the original implementation.
