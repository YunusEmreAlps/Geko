# Changelog

## v0.3.0 (2026-12-23)

Highlights:

- **Compare two test runs.** `geko run --baseline` and `geko compare-runs` show
  which error groups are new, recurring or no longer observed, also in the
  GitHub Action and through MCP.
- **Hand over a failure offline.** `geko evidence preview`, `pack` and `inspect`
  turn a run report into a checked, redacted package.
- **See dependencies in a trace.** The service map shows database, cache,
  external API and messaging operations, and follows Span Links.
- **Change settings without a restart.** Administrators can edit retention,
  capacity, redaction, trace links, owners, budget limits and the digest.
- **Triage and notifications that hold.** A muted or resolved group keeps its
  state while it is active, and a failed webhook delivery is retried.

Upgrading from v0.2.0:

- The first start upgrades the database from schema 20 to 23 in one
  transaction. v0.2.0 can't open it afterwards, so back up the file first if
  you may need to go back.
- A state or note that v0.2.0 already expired is not restored. Mute or resolve
  such a group again.

All changes:

- Retry new and reopened group notifications for up to 24 hours when a webhook
  is unreachable or temporarily failing, with per-webhook backoff and without
  repeating delivered messages. Previously one failed delivery, or one failed
  query while checking for new groups, dropped the notification permanently.

- Keep an error group's resolved or muted state, note and issue link while the
  group is active. Previously they expired one retention period after they were
  set, so a muted group that kept failing reopened after seven days by default.
  They are now removed once the group has received nothing for the whole
  retention period. Opening an existing database upgrades it to schema 23.

- Build with Go 1.26.12 and update `golang.org/x/net` to v0.64.0 for
  GO-2026-7037, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052.

- Add a real KafkaJS/official OTel SDK propagation pilot with separate producer
  and consumer processes, exact broker-offset and exception-hash checks,
  best-effort/live-strict/strict-ingest validation and sanitized reports. Add a
  bounded Kafka CI job, contract tests and EN/TR compatibility instructions.

- Extend the trace service map with bounded database, cache, external API and
  messaging operation observations. Show exact in-snapshot Span Link correlation
  with accessible evidence navigation, compatible-kind semantic classification
  and client/server deduplication. Preserve strict privacy and capture defaults;
  Kafka/target labels use explicit retention opt-ins. Add synthetic examples,
  EN/TR guides, bounded-render and protocol/transfer regression tests.

- Add opt-in strict evidence packages to the GitHub Action using the existing
  preview/pack/inspect CLI. Upload only locally verified packages when enabled,
  expose package status/path and keep raw fallback disabled on failure. Preserve
  default behavior, child exit codes and explicit privacy/coverage limitations.
  Cover failed-child status and strict comparison packages in the CI contract.

- Add English/Turkish documentation with a guide-preserving language selector,
  12 reviewed Turkish guides and localized navigation/development notices.
  Preserve command examples, shared screenshots and stable heading anchors;
  check both locale builds, language metadata and translation coverage in CI.

- Add a docs-only Docusaurus site under `website`, sharing an explicit allowlist
  of Markdown guides, with development-version labels, a getting-started guide,
  Netlify configuration and independent CI/build/audit checks. Preserve the Go
  build and source-readable release documentation.

- Clarify evidence CLI summaries with explicit integrity/privacy status, UTC
  timestamps, unknown versus zero counts, truncation and comparison presence.
  Keep preview timestamps provisional and preserve JSON/package formats.

- Run CI browser checks against the checksummed Linux snapshot archive instead
  of a separate source build. Record archive/binary digests, version and commit
  alongside browser artifacts; validate provenance with focused contract tests.

- Accept integrity-checked evidence package directories in `compare-runs`,
  reusing the exact verified snapshot bytes and existing partial-data semantics.
  Preserve ID/file inputs and reject changes to any packaged artifact.

- Extend the existing synthetic run/MCP walkthrough with opt-in strict evidence
  packaging and integrity checks for both phases, preserving partial comparison
  semantics and separate child exit codes. Add contract tests to CI.

- Add offline `geko evidence preview`, `pack` and `inspect` for bounded run-report
  handoff, with a versioned SHA-256 manifest, recomputed optional comparisons and
  strict trace redaction by default. Preserve unknown counts and declared scope.
- Validate rooted regular files and captured bytes, refuse existing output paths
  and omit unrelated source files. Integrity checks do not verify privacy,
  authorship, test outcomes or automatic run-membership restoration.

- Compare observed entry-span timing side by side with independent partial-data
  scope, reusing the existing bounded read snapshot. Qualify long child spans
  using recorded kinds/protocol keys without inferring protocols from names.

- Show bounded observed timing for a selected span, with direct-child interval
  coverage, overlap and links to long children. Suppress totals for partial or
  inconsistent data and distinguish unattributed wall time from CPU/self time.
- Verify referenced dashboard asset delivery in release smoke checks, including
  modules, content types, bounded sizes and hashes; test the archived Linux
  snapshot binary in CI. Asset delivery is separate from browser execution.

- Add an opt-in, disposable-database write-stage diagnostic and record export
  tail-latency experiments. Retain production checkpoint and writer behavior
  because local measurements did not establish a consistent end-to-end gain.

- Reserve ingest slots in FIFO order to prevent new exports overtaking queued
  requests. Return canceled/expired reservations and retain live limit changes.
- Measure concurrency with optional fixed total work, rotated repeated rounds,
  synchronized clients, request percentiles and refusal causes. Update nightly
  summaries to expose spread and keep every refused round regression-visible.

- Extend the official Go SDK compatibility fixture to gRPC, including
  signal-specific protocol precedence and link/event/numeric-type checks.
- Add a distinct published v0.2.0 Action release gate alongside checkout-Action
  testing, with comments disabled and no source-built binary override.

- Preserve bounded OpenTelemetry Span Links, event scalar attributes, trace context,
  schema URLs and producer dropped counters across SQLite and OTLP export.
  Distinguish legacy unknown metadata and Geko filtering in the trace inspector.
- Add exact per-location `attribute_retention` lists with strict/HMAC protections
  and official SDK/protocol/Collector compatibility checks.
- Add explicit local Collector binary validation with bounded execution and
  private output, alongside static coverage diagnostics.
- Explain Collector validation coverage and retain privacy-safe historical
  Budget cardinality lower bounds without storing attribute values.

- Extend live operational settings to retention, storage capacity/full policy,
  shared HTTP/gRPC/import admission, redaction, Budget-history retention and weekly
  digest scheduling. Add admin preview/apply with current expiry counts, explicit
  destructive/privacy acknowledgment, env locks and atomic persisted publication.
  In-flight exports/writes keep captured policies; worker changes apply on ticks.
  Downloads and metrics use current policies. Raising capacity ignores stale full
  hints instead of unnecessarily evicting traces.
- Record a genuine coding-agent investigation of an instrumented synthetic defect,
  a source-linked fix, repeated workload and actual MCP comparison evidence.
- Validate published v0.2.0 Windows/Linux installer, checksums, demo, setup and MCP
  interaction; add a manual native/package-manager/release-install Action workflow.
  Native macOS, package managers, ARM64, hosted jobs and human study remain external
  validation gates rather than claimed successes.

- Select a successful reference trace explicitly from Compare traces, with a
  native form and an automatic-match reset. Validate the selected trace against
  the same clean HTTP 2xx and entry-identity rules as automatic matching in one
  read snapshot. Distinguish missing/ineligible references without substituting
  another trace; preserve results navigation and existing span limits. Existing
  CLI/MCP automatic comparison methods keep their behavior.

- Bring delivery evidence together on Connect: scoped recent-export observation,
  cumulative receiver counters, bounded storage metadata and the last requested
  Collector Doctor check's value-only summary. Preserve setup on diagnostic
  failure and local return context through Collector refresh/sample checks.
  Do not scrape Collector sources from Connect or infer delivery from global
  historical counters. Existing doctor commands keep their behavior.

- Save up to 12 named project/filter views locally in the browser and resume
  the last list context from Overview. Add optional recent investigations with
  up to 20 trace IDs and visit times. Scope preferences by signed-in identity
  and role; omit search text, protected attribute digests, run/group IDs and
  trace payloads. Include removal, corrupt-storage recovery and mobile/keyboard
  access while keeping normal filters available without JavaScript.

- Apply Telemetry Budget reporting limits live from Settings or an admin API.
  Persist the policy before publishing it, sharing revision checks with trace
  links and ownership. Keep counters, session IDs, cardinality observations and
  hourly volume history; current limits apply to historical reports as well.
  Preserve collection settings and bound tracked service rows across rule
  changes. Budget enablement, attributes and history workers remain restart-only.

- Administrators can save service/application owner mappings from Settings or
  the ownership API without restarting the server. The dashboard, HTTP MCP and
  notifications share immutable published rules; separate CLI/stdio processes
  load configuration on startup. Ownership and trace links share revision and
  atomic YAML persistence, with environment locks and value-free audit records.

- Improve daily investigation workflows: repeated Connect checks fetch fresh
  data without resetting their observation window; trace links preserve the
  filtered results destination. A full-width span reader retains navigation
  state, and missing traces offer receiver, connection and retention checks.
- Compare bounded per-operation span counts, evidence and inclusive durations
  from a single SQLite snapshot. Version, service and run-ID fields suggest
  bounded recent retained values while keeping manual entry available. Limits
  and incomplete comparisons are disclosed; no schema migration is needed.

- Simplify the span inspector into one surface: compact properties adapt to
  panel width, counted attribute groups open independently, and empty groups
  show zero without an extra click. Remove repeated heading fields and the
  inspector's separate scrollbar; exceptions and source links remain accessible.

- Fix the Go checkout example's default exporter transport: use local HTTP
  when no OTEL endpoint or TLS setting is supplied, while preserving explicit
  transport configuration. Add real export-destination regression tests.
- Put selected span exceptions before the waterfall and service map on small
  screens. Keep durations and all Budget usage columns readable without
  sideways scrolling. Mobile Settings gains a labelled section selector with
  deep-link/history support and a complete no-script fallback. Budget hours
  containing only unattributed volume now display their usage.

- Fix responsive action/popover overflow with long service and viewer names;
  mobile Menu/Search retain keyboard and no-script access. Go checkout now
  provides a scenario landing page and explicit first-request instructions.

- Administrators can save external trace-link URLs/names from Settings or the
  runtime settings API and apply them without restarting. Revision checks,
  env locks, comment-preserving YAML replacement and value-free audit records
  protect updates. Other server settings remain restart-required in this slice.

- Rework the narrow-screen layout: navigation folds behind a Menu button
  (expanded without JavaScript), trace and error-group tables become stacked
  rows, and filters share rows. Settings uses quiet section tabs and shows
  live settings as a property card with a save bar. First-run guidance on
  Traces reads as numbered steps.

- Refine the investigation UI: keep selected evidence visible above a compact
  trace workspace, disclose secondary evidence and utility actions, bring
  Connect verification forward, and prioritize Budget volume over reference
  text. Settings gains section navigation; mobile retains trace-ID lookup.
  Improve placeholder/graph contrast and distinguish status message states.

- Optional Telemetry Budget volume history retains bounded hourly session
  checkpoints across restarts (schema 21). UTC-hour selection and complete-hour
  service comparisons are available in the UI, CLI and API. Cardinality stays
  process-local. Checkpoint gaps, capacity failures and bounded-history losses
  are disclosed; trace acknowledgements and eviction semantics are unchanged.
- The first Linux nightly benchmark baseline is recorded with GitHub artifact
  SHA-256 provenance. Nightly checks now require that baseline and self-test
  deliberate regressions, incomplete measurements, platform mismatches and
  refused exports, including a single refusal hidden by the round median.

- Compare explicit test runs in the CLI, dashboard, query API and read-only
  MCP. Bounded portable `run.json` snapshots preserve observed evidence across
  CI jobs; groups are newly observed, recurring or not observed. Missing,
  truncated or mismatched evidence is unavailable; usable comparisons remain
  partial and never automatically resolve groups or claim a verified fix.
- `geko run --baseline` captures the baseline before the candidate starts,
  appends the comparison to reports and preserves child exit codes. The Action
  accepts an explicit baseline, exposes comparison/run-ID outputs and uploads
  artifacts with per-run names. No automatic cross-PR baseline selection,
  storage migration or extra ingest-time metadata is added.

- Real Node.js, Python, Java and .NET SDK examples exercise successful and
  failing loopback requests, carry resource/run metadata and flush before
  exit. A token-protected end-to-end smoke test verifies stored trace outcomes,
  exception stacks and run filtering, with a dedicated CI job.
- Connect's real-SDK integration tests cover incorrect endpoint/credentials,
  missing run IDs and idle applications without treating absent samples as
  evidence that instrumentation is missing.

- Connect offers an explicit 60-second observation window with namespace,
  environment, version, run ID and a trace link from accepted OTLP exports.
  Observations are bounded to 128 service identities in memory and expire
  after five minutes. Receiver rejections remain global context; missing
  samples are inconclusive, not proof of missing instrumentation.
- The real Go SDK example reads resource environment variables, so Connect
  and `geko run` service, namespace and run-ID settings reach Geko.
- Scoop and Homebrew metadata now target the published v0.2.0 checksums.
  `scripts/release-smoke.py` checks an installed binary's version, seeded demo
  readiness and absolute MCP setup paths without publishing anything.

## v0.2.0 (2026-11-23)

- `investigate_group` lists the 10 oldest and 10 newest version pairs of a
  group with more than 20, with `version_count` and `versions_truncated`, so
  an agent no longer mistakes the 20th oldest release for the latest.
- `geko mcp setup` resolves the configuration and database the way `geko serve`
  would in the current directory, including an implicit `geko.yaml` with a
  relative `db_path`, and pins their absolute paths. A client started in
  another directory reads the same database. Token values are never written.
- Group notes, issue links, triage states and pins are held to `max_db_mib`
  like exports, also before the first export after startup. The dashboard
  explains a refused change as a capacity limit instead of a server error.
- `geko run --report DIR` removes an earlier run's traces from `DIR`, and
  `report.json` records the report's `limit`, which the Action validates
  instead of a copy of the number.
- `TestUpgradeMeasurement` upgrades a copy of an older database and records
  peak main/WAL size, an interrupted upgrade and a concurrent reader; see
  `docs/benchmarks/2026-11-23-upgrade-schema15-20.json`.
- MCP investigations always return the selected primary evidence first,
  independently of the first 100 timeline spans and ten-detail evidence limit.
  `evidence_has_more` discloses additional omitted details.
- Run reports publish `report.json` with an explicit available/unavailable
  collection state. Query or artifact errors invalidate stale counts. The
  Action reports unknown failures and warns instead of presenting zero,
  while preserving the child command's exit code.

- Shared group identities and exact hourly totals replace per-trace identity
  copies. Whole hours read weighted totals; at most two boundary hours read
  actual members. Pin/assignment changes, late spans, retries and eviction
  update totals transactionally. Export preparation is limited to the affected
  batch, and unchanged extrema are not reread on each deletion. Narrow and
  alternate-evidence paths remain exact; high partition diversity is measured
  separately rather than hidden by a constant-time claim (schemas 17 and 20).
- Storage shows persistent capacity losses per application, including labels
  with no remaining spans. Old global losses are explicitly unattributed;
  retention is excluded. A bounded 512-label/512-byte ledger sends excess
  application memberships to visible overflow without losing the global trace
  count (schemas 18–19). A failed export rolls all related changes back.
- Startup explains `reject` blocking on an oversized physical file even when
  pages are reusable, with compact/limit/policy recovery choices. No automatic
  VACUUM or deletion is added to startup.
- Product, security and performance agent reviews informed the follow-up
  acceptance criteria tracked in `docs/roadmap.md`.
- `scripts/bench-paired.py` runs alternating baseline/candidate measurements,
  saves binary and workload hashes, and marks incomplete runs. The comparator
  reads paired candidate medians and rejects unfinished measurements. Native,
  concurrency and million-span capacity benchmarks were repeated; the capacity
  record documents schema 16's query gain and reduced retained history.
- Schema 16 backfills compact primary-evidence facts for error grouping and
  refreshes them within each export. Normal group queries avoid rereading span
  JSON while preserving exact counts, time windows, outcomes and application
  reassignment. Search and alternate-evidence filters keep the existing query;
  oversized historical metadata uses an indexed fallback instead of another
  large copy. Grouping still scales with the number of matching failures.
- Demo seeding keeps all 2,400 traces while writing at most 1,024 spans per
  export, reducing startup's durable commits from 60 to 12. The startup test
  allows for slow Windows CI storage, bounds browser and HTTP waits, and
  always waits for the demo server to stop after an assertion fails.
- `investigate_group` on `/mcp` and `geko mcp` returns, in one call, a group,
  its latest trace with span timings, the spans that recorded evidence with
  their exceptions, stack traces and code locations, the latest successful
  request to the same operation, and the versions the group's traces came
  from. Other span attributes stay out, as with `get_trace`.
- `geko mcp setup claude-code|cursor|vscode [--server URL]` adds Geko to the
  client's project configuration and keeps every other server in it.
- A GitHub Action (`action.yml`) runs a test command through `geko run`,
  writes the failing traces to the job summary, comments them on the pull
  request, updating its own comment on later pushes, and attaches each trace
  as OTLP JSON. `geko run --report DIR` writes the same report, the failure
  count and the traces. Telemetry text in the report is quoted as code, so
  planted mentions, links and images stay plain text.
- `owners` (`GEKO_OWNERS`) maps services and applications to teams. New and
  reopened group notifications add the owner, and error groups, the group
  summary, Settings and the MCP group tools show it.
- `GEKO_DIGEST=monday 09:00` sends every webhook a weekly digest of its
  applications' active, new, reopened, resolved and largest groups.
- **Download failure bundle** saves a group, its note and its ten newest traces
  in one file, and **Import a failure bundle** restores them into another
  instance, copying the note when the group there has none.
- **Settings → Storage → By application** shows each application's share of
  the stored spans and of the size limit, and the owner `evict_fair` evicts
  from first. `evict_fair` now looks the largest owner up every 10 seconds
  instead of every second.
- `scripts/bench-compare.py` and a nightly benchmark workflow compare
  `bench-native.py` and `bench-ingest-concurrency.py` with a baseline and fail
  on a regression beyond a factor, or any export refused with HTTP 503.
  `scripts/soak.py` sends a million spans into a database at its size limit,
  restarting the server halfway.
- `examples/service-map` reads `OTEL_RESOURCE_ATTRIBUTES`, so `geko run`
  attributes its trace to the run.
- `geko demo` seeds six hours of synthetic traces from seven services into a
  temporary database, keeps adding live traces, serves them and opens the
  dashboard, with no clone, exporter or configuration. Its error groups include
  a reopened, a muted and a noted group, and Version regressions flags the
  release that made payment timeouts frequent. Any address other than loopback
  serves it read-only to anyone, rate-limited per client;
  [`deploy/demo`](deploy/demo/compose.yaml) runs it behind Caddy.
- `geko serve --open` opens the dashboard once Geko is listening.
- `read_only` (`GEKO_READ_ONLY`, `geko serve --read-only`) refuses exports,
  triage, pins, notes, imports, application mappings and notification tests
  with HTTP 403, and shows every page as a viewer sees it.
- Install scripts for Linux, macOS and Windows that verify the archive against
  `checksums.txt`, a Scoop bucket and a Homebrew formula in this repository, and
  `scripts/update-packages.py` to refresh both after a release.
- `scripts/record-walkthrough.mjs` records the walkthrough from Error groups to
  the evidence span and Version regressions on the demo dataset.
- Version comparison reads the 10,000 most recent traces of each version from
  an index of the entry span's version, and says when it sampled: 854 ms to
  126 ms over 100,000 traces, and bounded however long the window. Schema 15
  adds that projection and an index of entry spans by operation.
- Comparing a failing trace with a success looks the operation up when none of
  the 1,000 newest successes matches: 451 ms to 6.8 ms over 100,000 traces.
- An export into a database at its size limit evicts once instead of failing
  and rewriting the export up to eight times, and `evict_fair` reuses the
  largest owner for up to a second instead of reading every `trace_services`
  row per attempt: 57 ms to 9.9 ms with `evict_oldest`, 161 ms to 12.7 ms with
  `evict_fair`, per 100-span export.
- Webhook checks group only failures received since the previous check unless
  one of them belongs to a group not yet seen: 200 ms to 2.6 ms per check over
  20,000 failing traces.
- Read connections map the database file and stay open between bursts. Error
  grouping, which also stopped joining pins and entry mappings it never used,
  takes 39 ms instead of 87 ms over 2,500 failing traces. `geko compact` now
  reports another process holding the file open instead of leaving it
  unshrunk, which a mapped file caused on Windows.
- The trace receiver waits up to two seconds for a free ingest slot before it
  refuses an export with HTTP 503 or gRPC `Unavailable`. An export that waits
  holds no payload, so the receiver's memory bound is unchanged. Eight
  exporters against the default four slots lost half of their exports before
  this change and lose none now.
- The application filter list no longer reads every stored span. It walks the
  namespace index one distinct application at a time, which takes 0.43 ms over
  50,000 spans instead of 64.76 ms, with 28 allocations instead of 3,236. Every
  page that offers the filter paid that cost; the Failures page went from
  247.75 ms to 2.52 ms over 17,408 failing traces.
- Filtering failures or error groups by an application that no stored span or
  assignment resolves to answers from an indexed lookup instead of examining
  every trace: 341 ms to 0.08 ms over 100,000 traces.
- Overview counts every failing trace in the window from an index, and reports
  the operation breakdown from the 10,000 most recent of them when there are
  more, which the page states. It no longer reads one span per failing trace in
  the window: 941 ms to 84 ms over 200,000 failing traces.

- [Collector Doctor](docs/collector-doctor.md) adds optional Collector YAML and
  Prometheus metrics analysis to `geko doctor` and Settings. Reports include
  pipeline findings, counter increases, queue pressure, and suggested actions.
  The dashboard can compare two metrics scrapes five seconds apart.
- [Telemetry Budget](docs/telemetry-budget.md) reports accepted OTLP span volume,
  hourly service limit overages, and high-cardinality attributes in Settings,
  `geko budget`, and `GET /api/v1/budget`.
- `geko run --server` uses separate query and ingest credentials and summarizes
  traces by run ID, indexed by SQLite.
- Ingest batches trace and service projection writes. Schema 14 skips
  exception JSON parsing for spans without events.
- Optional HMAC search matches exact values for configured custom span
  attributes on **All traces**.
- The Docker image includes a writable temporary directory for SQLite's
  larger ingest transactions.

- **Pin trace** keeps a trace past retention and capacity eviction. Pinned
  traces are marked in lists and on the trace page, filtered with `pinned=true`
  in the dashboard and `/api/v1/failures`, and counted in Settings. Triagers can
  pin and unpin; the audit log records `trace.pin` and `trace.unpin`.
- `GEKO_INGEST_APPLICATIONS` (or `ingest_applications:` in `GEKO_TOKENS_FILE`)
  binds ingest tokens to applications. Spans without `service.namespace` get
  the token's application; exports naming another application are refused
  with HTTP 403 or gRPC `PermissionDenied`. Settings and Connect show bindings.
- `GEKO_APPLICATION_WEBHOOKS` sends each application's new and reopened error
  groups to its own webhook; `GEKO_WEBHOOK_URL` then receives the other
  applications' groups. Settings lists each webhook's host, and **Send test
  notification** tests them all.
- The database migrates to schema 12, which adds the `trace_pins` table.

## v0.1.0 (2026-11-14)

First tagged release: everything in the [roadmap](docs/roadmap.md) phases 1 to 6,
and the first items of phase 7.

### Team use

- Triage tokens (`GEKO_TRIAGE_TOKENS`, or `triage:` in `GEKO_TOKENS_FILE`) read
  and resolve, mute or reopen error groups. Callers have the `viewer`,
  `triager` or `admin` role, the sidebar shows who is signed in, and pages hide
  actions the role can't use.
- Sign-in through an authenticating proxy such as oauth2-proxy:
  `GEKO_PROXY_USER_HEADER`, `GEKO_PROXY_TRUSTED_IPS`, `GEKO_PROXY_ROLES` and
  `GEKO_PROXY_DEFAULT_ROLE`.
- Error groups record who resolved or muted them, and `set_group_state` on
  `/mcp` is available to triagers.
- `GEKO_AUDIT_LOG` appends one JSON line per sign-in, sign-out and change.
- Error groups take a note and an issue link, shown in the group list and
  returned by `list_failure_groups` on `/mcp`. Triagers can edit them.
- **Copy as bug evidence** on trace pages and group summaries copies a Markdown
  description with links back to Geko, ready to paste into an issue.
- `trace_link_url` (`GEKO_TRACE_LINK_URL`) adds an **Open in Tempo** button to
  trace pages; `trace_link_name` changes the tool name.
- Error group titles show the classification instead of generic Go error types
  such as `*errors.errorString`.
- A container image for `linux/amd64` and `linux/arm64` at
  `ghcr.io/yunusemrealps/geko`; the Compose setup uses it.

### Privacy

- E-mail addresses, payment card numbers, IBANs and Turkish identity numbers
  are masked as `[email]`, `[card]`, `[iban]` and `[tckn]` before storage.
- Redaction defaults to `strict` once `GEKO_ACCESS_TOKEN` is set. Set
  `GEKO_REDACTION=best_effort` to keep exception messages and stack traces.

### Upgrading

- The database migrates to schema 11, which adds who changed a group's state
  and group notes.
- A token-protected instance without an explicit `redaction` setting switches
  to `strict` for new spans.
- Read token and triage token names must differ.
