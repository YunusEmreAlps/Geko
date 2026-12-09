# Local Linux performance — 2026-12-09

Measured the current Geko source with the unchanged nightly harnesses. These are
local synthetic observations, not a hosted CI result or a production capacity
guarantee. No production configuration, writer policy or CI baseline was changed.

## Method

- Source HEAD: `1741bd711a135f5eecab1ed40a4c6eae16a5c85a`. Pending changes affect the
  Action, tests and documentation; no Go source, go.mod or go.sum differs from HEAD.
- Fresh Linux/amd64 executable cross-compiled using Go 1.26.11, CGO disabled and
  VCS stamping disabled. Binary, harness and fixture digests are in the
  [provenance record](2026-12-09-linux-performance-provenance.json).
- Docker Desktop Linux, four CPU quota and 3 GiB limit shared by client/server.
  The harness reports 12 visible logical CPUs; that does not override the quota.
  Nine other user containers were running. They were not stopped; this was not
  a dedicated or otherwise idle host. External networking was disabled.
- Each process used a fresh database on the temporary Linux container filesystem,
  not a Windows bind-mounted database. Default durable commits/checkpoints were
  retained; the controlled sweep used four ingest slots.
- OTLP/HTTP JSON: 64 two-span traces per export, all HTTP 503/error fixtures.
  Native measurement: three rounds, 128 sequential exports, 16 new-connection
  exports, then 128 exports over four connections and warmed API/page requests.
  Each native round implies 34,816 spans from accepted exports; the HTTP
  harness does not independently recount the stored span rows.
- Controlled sweep: three rotated rounds at 1/4/16 exporters; 32 warmups and
  512 timed exports per level. Warmups are excluded from timed throughput.
  Native and controlled suites ran sequentially; no builds/tests ran alongside.

Reproduce the workloads with the existing scripts in the same constrained Linux
environment (build preparation is outside the timed measurement):

```sh
CGO_ENABLED=0 go build -buildvcs=false -o bin/geko ./cmd/geko
python3 scripts/bench-native.py --binary bin/geko --batches 128 --rounds 3 --out native.json
python3 scripts/bench-ingest-concurrency.py --binary bin/geko --connections 1,4,16 --ingest-concurrency 4 --total-exports 512 --rounds 3 --out ingest.json
```

## Native process results

The middle column is the median of three round statistics. The range covers
those three statistics, not individual requests or a confidence interval. The
p95 row is the median of per-round p95 values, not a pooled-request percentile.

| Metric | Median of rounds | Round range |
| --- | ---: | ---: |
| Export median | 43.22 ms | 39.54–44.18 ms |
| Export p95 | 94.71 ms | 72.95–101.23 ms |
| New-connection export median | 46.30 ms | 29.59–56.16 ms |
| Sequential ingest | 2,741 spans/s | 2,360–2,775 spans/s |
| Four-connection native phase | 3,918 spans/s | 2,292–4,072 spans/s |
| Failures API mean | 4.93 ms | 2.71–6.41 ms |
| Evidence search API mean | 5.62 ms | 4.57–6.10 ms |
| Trace API mean | 2.14 ms | 1.74–3.31 ms |
| Failures page mean | 6.93 ms | 3.14–7.57 ms |
| Error groups page mean | 5.15 ms | 1.97–6.07 ms |
| Overview page mean | 116.96 ms | 106.66–180.14 ms |
| Post-ingest resident memory | 37.60 MiB | 36.97–38.44 MiB |
| Database growth per accepted span | 832.70 bytes | 827.90–849.70 bytes |

The fixture is dense and uniformly failing. Fast group/search results here do
not establish performance for arbitrary cardinality, large history or a full
database. Memory is sampled resident size, not a measured peak. Bytes/span include
main-file, WAL and SHM growth at the sampled point; they are not a compression
ratio or a steady-state guarantee.

## Controlled equal-work concurrency

Rates and latency statistics are medians across three rounds. Ranges cover
per-round rates. Latencies include the accepted request response time; the
aggregate time per accepted export is not an individual-request latency.

| Exporters | Accepted spans/s | Round range | Accepted p50 | Accepted p95 | HTTP 503 refusals, all rounds |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 2,646 | 2,617–3,112 | 42.77 ms | 81.13 ms | 0 |
| 4 | 4,249 | 4,167–4,529 | 111.93 ms | 190.95 ms | 0 |
| 16 | 4,231 | 4,022–4,498 | 467.97 ms | 714.25 ms | 0 |

All 4,608 timed controlled exports were accepted, representing 589,824 spans
according to accepted responses. All nine individual observations had zero 503s;
no median hides a refused round. The three native rounds also recorded no 503s
and their derived counts matched the generated workload. This is not an independent stored-row check, crash-recovery test or
long-running capacity/retention test.

## Interpretation and historical context

Four exporters gave the best median rate in this run. Sixteen did not increase
throughput: the round-rate ranges overlap, while accepted-request p95 rose from
190.95 ms to 714.25 ms (about 3.74x). This supports keeping concurrency bounded;
it does not isolate admission, SQLite CPU or filesystem commit time as the cause.
No writer, durability or concurrency change is justified by this measurement alone.

The native export median ranged from 39.54 to 44.18 ms, and Overview round means
from 106.66 to 180.14 ms. Host variation is visible even with the same binary.
The existing [CI baseline](ci-baseline.json), measured on a hosted four-CPU Linux
runner on 2026-11-24, has the same 128-batch workload but a different host/storage
environment. Its 16.32 ms export median, 19.33 ms export p95 and 49.46 ms Overview
mean are historical context, not a same-host regression verdict for this run.
The baseline and 1.5x CI threshold were left unchanged.

The [2026-11-28 Linux experiment](2026-11-28-prepared-insert-linux.json) used
512 native batches and a different database size. Its numbers are not an
equal-work comparison with the current 128-batch native result. The earlier
closed writer experiment remains closed; this run makes no optimization claim.

## Raw evidence

- [Three native rounds](2026-12-09-linux-performance-native.json)
- [Nine controlled observations and summaries](2026-12-09-linux-performance-ingest.json)
- [Source, executable, workload and environment provenance](2026-12-09-linux-performance-provenance.json)

Both harnesses exited zero. Digests, exact round/level coverage, native derived
span counts and per-observation acceptance counts were checked before publishing
this record. The disposable benchmark container was removed; existing user
containers and data were not changed. No hosted workflow, release or commit ran.
