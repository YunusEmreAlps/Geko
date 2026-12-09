# Storage diagnosis — 2026-12-09

Follow-up to the [local Linux performance measurement](2026-12-09-linux-performance.md).
The throughput plateau also appears without HTTP, admission, JSON decoding or
the Python client. Storage profiles locate waiting at the bounded writer, while
SQLite execution accounts for much of the sampled CPU work. No production
optimization or configuration change was adopted.

## Scope and reproduction

Used the existing `BenchmarkConcurrentIngest` and `TestTailLatencyMeasurement`,
cross-compiled from current source using Go 1.26.11 for Linux/amd64. Runs were
sequential in a four-CPU, 3 GiB Docker Desktop Linux container, with external
networking disabled and fresh databases on the temporary Linux filesystem.
Other user containers were left running. This is not a dedicated host or CI.

Reproduce inside that constrained Linux environment:

```sh
CGO_ENABLED=0 go test -c -o bin/sqlite.test ./internal/storage/sqlite
./bin/sqlite.test -test.run='^$' -test.bench='^BenchmarkConcurrentIngest$/^producers=4$' -test.benchtime=512x -test.count=1 -test.cpuprofile=cpu-4.pprof -test.blockprofile=block-4.pprof -test.mutexprofile=mutex-4.pprof
./bin/sqlite.test -test.run='^$' -test.bench='^BenchmarkConcurrentIngest$/^producers=16$' -test.benchtime=512x -test.count=1 -test.cpuprofile=cpu-16.pprof -test.blockprofile=block-16.pprof -test.mutexprofile=mutex-16.pprof
GEKO_TAIL_MEASURE_OUT=stages.json GEKO_TAIL_MEASURE_VARIANTS=default ./bin/sqlite.test -test.run='^TestTailLatencyMeasurement$' -test.count=1 -test.v
```

These are single diagnostic passes. Profiles include setup, benchmark calibration,
warmups and verification. Their rates must not be treated as unprofiled HTTP
throughput or compared as an optimization candidate. No disabled-checkpoint or
prepared-statement variant was run.

## Storage-only concurrency

| Producers | Timed exports | Spans/s | Request p50 | Request p95 |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 512 | 4,459 | 104.8 ms | 193.0 ms |
| 16 | 512 | 4,178 | 455.2 ms | 719.6 ms |

The existing benchmarks check actual SQL row counts after timing. Each timed
case plus 32 warmups requires 69,632 spans and 34,816 traces; those assertions
passed. This is stronger row-count evidence than the HTTP harness's derived
`stored_spans` field, but it is not a crash-recovery test.

The [store admits four concurrent write callers](../../internal/storage/sqlite/store.go).
In the four-producer block profile, `WriteSpans` accumulates 60.58 goroutine-seconds
waiting for the result channel. At sixteen producers it accumulates 185.41
goroutine-seconds at the write-slot channel and 66.67 at the result channel.
These are summed goroutine blocking durations, not elapsed request times or
CPU percentages; they can exceed total process wall time. The HTTP benchmark
has its own admission layer and was not directly profiled here.

Application mutex contention was not the dominant observed wait. Sampled CPU
work instead includes SQLite's VM execution subtree: 68.85% with four producers
and 67.69% with sixteen. In the four-producer source annotation, the span insertion
path accounts for about 45.42% of sampled CPU and failure-group refresh for
34.03%. These are CPU samples, not the fractions of HTTP latency.

## Default serial write stages

This separate diagnostic excludes the writer queue and batching. It measures
512 exports after 32 warmups, retaining `synchronous=2` (FULL) and automatic
checkpoints at 1000 pages. SQLite reports version 3.54.1.

| Stage | p50 | p95 | Maximum |
| --- | ---: | ---: | ---: |
| Begin/capacity | 0.064 ms | 0.116 ms | 0.512 ms |
| Insert and projections | 17.206 ms | 36.436 ms | 61.081 ms |
| Commit | 6.357 ms | 16.535 ms | 137.694 ms |
| Total | 24.975 ms | 51.378 ms | 158.586 ms |

Across the measured serial samples, insertion consumes about 70.2% of summed
stage elapsed time and commit 29.6%; begin/capacity takes about 0.3%.
Percentiles are not additive. These shares do not describe an HTTP request's
latency breakdown. The maximum observed WAL size was 4.27 MiB. File sizes do
not directly establish when a checkpoint ran or explain every commit outlier.

Duplicate resend, graceful-close/reopen counts and database integrity checks
passed. Reopened counts were 69,632 spans and 34,816 traces. No durability,
checkpoint or admission limit was relaxed to obtain these observations.

## Decision

Retain the current bounded writer and durable acknowledgement. More producers
queue for the same storage path; this run provides no reason to raise the
concurrency limits or acknowledge before commit. SQL insertion and failure-group
refresh are concrete targets for a future bounded experiment. A change still
needs the existing same-host paired measurements and correctness/race gates;
one profile does not establish a safe optimization.

The earlier HTTP report/provenance was corrected to identify span counts as
derived from accepted exports. Its raw timings and measured results are unchanged.
No production Go code, database schema, dependency, hosted baseline, release or
commit was changed. The initial sandbox profile decoder timed out; subsequent
local decoding completed after measurement, without affecting timed samples.

- [Raw serial stage samples](2026-12-09-storage-stages.json)
- [Diagnostic summaries and provenance](2026-12-09-storage-diagnosis.json)
- [CPU/block/mutex summaries](2026-12-09-storage-profiles.txt)

Full binary profiles and the test executable remain under ignored
`bin/performance-diagnosis-2026-12-09/`. The disposable container was removed.
