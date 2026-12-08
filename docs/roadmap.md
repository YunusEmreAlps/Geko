# Implementation status

This checklist distinguishes implemented functionality from planned work.
The release used for this validation is [v0.2.0](https://github.com/YunusEmreAlps/geko/releases/tag/v0.2.0).

## Docusaurus implementation slice (approved 2026-12-08)

Goal: a small development-documentation site in `website/`, consuming the
existing `docs/` Markdown directly. Use stable MDX with portable syntax fixes,
explicit publication allowlist, GitHub links for source/history, existing gecko
SVG and system fonts. No sibling-folder dependency, blog, i18n, analytics,
search service, historical version copies, deployment or user-owned commits.

Architecture: private npm package + its own lock/Node version; classic docs-only
site, root overview and grouped sidebar. Global non-dismissible development
banner plus local source-only labels and a v0.2.0 baseline link (not a claim that
v0.2.0 is the latest release). Site-only CI; Go compile/release does not run npm.
Netlify root build enters `website`, runs `npm ci && npm run build` and
publishes `website/build`; site URL uses Netlify URL or local fallback.

- [x] Add built-site acceptance tests: only allowed sitemap pages, working local
      links/anchors/assets and development labels; observe RED before site exists.
- [x] Add `website/package.json`, config, sidebar, CSS, logo and lockfile. Normalize
      only incompatible Markdown and links to files outside published guides.
      Add a concise getting-started guide; preserve GitHub/release readability.
- [x] Build using stable MDX and broken-link failures. If repeated escapes,
      duplicated content or custom transforms are necessary, reassess the renderer
      instead of creating a generic importer. Preserve existing Go release docs.
- [x] Add Netlify config, independent docs CI and maintainer commands. Verify clean
      Linux install/build, responsive light/dark rendering and excluded records;
      inspect screenshots, obtain fresh review and record evidence. No publish.

Validation (2026-12-08): source HEAD `95e23f8` started clean. The initial
built-site tests failed before site files existed. Stable MDX compiled the
shared guides after portable link/warning edits; a broken H1 anchor was caught
and replaced with an explicit Query failures section. Four final built-site
tests passed on Windows Node 22.21.1 and a clean Linux checkout copy using Node
22.20.0/npm 10.9.3 (both satisfy the pinned Node-22 package constraint). Linux
`npm ci` used only the committed/intended source inputs, not host node_modules.

Initial npm audit reported 23 inherited build/dev-tool advisories. Scoped
patched overrides (tinypool 2.1.2, serialize-javascript 7.1.5,
websocket-driver 0.8.3 and sockjs/uuid 11.1.1) passed production/dev compatibility
checks; final Windows/Linux audits report zero. Docs CI now gates high/critical
advisories. The overrides and upgrade policy are documented in website/README.
A relative-prefix npm install failed on this host; explicit website working
directories avoid a root npm manifest and are used by the deployment commands.

Playwright against the production Linux build passed 40 page/theme/width checks
(320/390/768/1440; light/dark), animated mobile navigation and a JavaScript-
disabled content check, with no page runtime errors. Drawer visibility and
geometry assertions wait for animation completion. Desktop and mobile captures
were visually inspected; no outer-page overflow was observed. The dev server
also rendered Get started in a real browser (its initial HTML is a client shell,
so a raw-HTML heading grep was not a valid dev-mode assertion).

Independent read-only review found no important defects; its Windows .exe build
example correction was applied. Netlify TOML/CI YAML, release doc paths, 186
repository Markdown links and git diff whitespace checks passed. Tests and
screenshots remain under ignored `bin/docusaurus-validation/`. The existing
Go CI and runtime were not changed; no hosted CI, Netlify site, release or commit
was created. The empty sibling Geko Docs folder remains untouched.

## Documentation locales (approved 2026-12-08)

Goal: keep English at `/` and publish complete Turkish guides at `/tr/`, with a
native language switcher preserving the current guide. Use Docusaurus i18n, no
external translation service or duplicate app frontend. Translate all 12 public
guides, navbar/sidebar/footer/development notice, preserve code/API/config names,
source-only labels, privacy qualifications and missing-vs-zero semantics. Keep
explicit English heading IDs in Turkish to preserve existing cross-doc anchors;
reuse original screenshots with a disclosure that their UI text is English.
Only en/tr are enabled until another locale has reviewed content.

- [x] RED: expand built-site acceptance to both locales, exact route/hreflang/
      lang coverage, translated content and missing-translation checks.
- [x] Root config/UI + overview/getting-started; parallel independent translation
      batches A (configuration/agents), B (investigate/server/evidence), C
      (connect/collector/budget/compatibility/walkthrough), each reviewed.
- [x] Production build + localized links/assets, 24 pages across locale sitemaps, no excluded
      routes/data in either locale. Verify language switching and responsive
      light/dark views, all translated guides present, no runtime errors.
- [x] Update site-maintainer docs, translation policy and CI checks; independent
      reviews and record validation. No commit/push/hosted deploy.

Validation (2026-12-08): source HEAD `3271f51` started clean. Expanded tests
first failed for missing Turkish routes/content. All 12 guides are now
translated; separate read-only reviews of three translation batches found no
important defects. Integration review also found no important defects; four
inherited English accessibility messages were translated after review.

Both locale builds compile with strict broken-link/anchor checks. Five built-site
tests pass on Windows Node 22.21.1 and clean Linux Node 22.20.0/npm 10.9.3.
They validate both 12-page sitemap allowlists, language/hreflang metadata,
localized development notices and edit-source links, references/assets,
excluded engineering records, translation presence and unchanged code fences.
The final Linux build includes the accessibility correction; npm audit reports
zero vulnerabilities. All 68 translated H2-H6 headings retain explicit IDs.

Production Chromium checks passed 80 locale/theme/page/width combinations
(English/Turkish, light/dark, 320/390/768/1440), plus four actual language
switches on mobile/desktop preserving the guide, heading hash and query string.
No outer-page overflow or runtime errors were observed; mobile drawer geometry
was checked after animations. Turkish content and development scope render
with JavaScript disabled. Desktop light/mobile dark captures were visually
inspected. Artifacts remain under ignored `bin/docs-i18n-validation/`.

Maintainer instructions cover translation updates, stable IDs, shared English
screenshots and adding another locale only with reviewed content. Existing
docs CI runs the expanded multilingual checks; no runtime Go behavior, hosted
CI, Netlify deployment or user-owned commit was changed or triggered.

Turkish editorial review (2026-12-08): three agents revised all 12 guides for
natural developer-facing language, followed by an independent language and
technical-fidelity review. Simplified literal translations, clarified version
and Collector instructions, standardized trace/span terminology, and polished
navigation, accessibility messages and the development notice. Corrected the
tag-count sentence template and ambiguous thousands separators in prose.
Privacy guarantees, partial/unknown/zero distinctions and actual English app
controls remain intact; no important review findings remain open.

Comparison with the pre-edit locale snapshot preserved all 49 code blocks,
116 link targets, 68 heading IDs, English bold UI labels and JSON substitution
placeholders. Fresh English/Turkish production builds and all five site tests
pass; whitespace and UTF-8 checks pass. Updated the maintainer translation
style policy. These are editorial changes; no commit or deployment was made.

## Current state

This page is an engineering ledger. For installation and daily use, start at the
[documentation index](README.md). Recent work is available in the checkout;
release availability must be checked against [the changelog](../CHANGELOG.md).

| Area | State / next dependency |
| --- | --- |
| Observed span timing and root comparison | Implemented with bounded, qualified observations; [usage](investigate.md#inspect-observed-span-timing). |
| Offline evidence packages | Preview, pack, inspect, readable summaries and verified package comparison implemented; [usage](evidence.md). |
| Archive-backed browser validation | CI wiring implemented and local archived-binary browser run passed; hosted execution is a separate result. |
| GitHub Action package upload | Next implementation slice; opt-in packaging is planned, not an existing Action input. |
| Test-case pilot and case comparison (21–22) | Await a sanitized real producer report and stable case/attempt/trace identities. |
| Client-attempt timing links and adapter (23/25) | Depend on the producer contract and demonstrated demand. |
| Platform/project/participant gates | Need actual observations; source tests, agent reviews and synthetic fixtures cannot complete them. |

[Detailed continuation plan](#agent-informed-continuation-2026-12-07) ·
[Phase 20](#phase-20-close-release-and-real-project-confidence-gaps) ·
[Phase 21](#phase-21-test-case-evidence-pilot) ·
[Phase 24](#phase-24-portable-investigation-package)

## Proposed next phases (2026-12-07)

**Status: implementation started for the slices below on 2026-12-07.**
The user authorized continuing the other work after reporting that Geko works
well in their test project. That is one user-reported trial, not an independently
observed two-project or five-participant study. Phases outside the selected
slices remain proposals; do not mark the whole sequence complete.
The source already implements run comparisons, selected successful baselines,
MCP investigation, dynamic settings, saved views, delivery diagnostics and
OTLP trace import/export. Their presence in source does not establish their
availability in a published release. Preserve the historical checklists below.
This proposal does not reopen the closed writer optimization experiment.

### Current execution slice (accepted 2026-12-07)

Use the current checkout and preserve existing uncommitted work and the user's
commit ownership. No new branch, commit, push, hosted workflow or scanner is
authorized. Apply writing-plans, executing-plans and test-driven-development to
these two independently verifiable tasks:

1. **Packaged asset delivery (phase 20).** Extend `scripts/release-smoke.py`
   with `validate_assets(base, documents)` and the existing Python tests. Discover
   script/stylesheet/icon/image asset URLs from actual dashboard and All traces
   HTML, deduplicate and verify status/content type, bounded size and SHA-256.
   Permit only `/assets/` on the given origin, disallow redirects and cap each
   body at 2 MiB, the set at 32 assets and its total at 8 MiB. Record additive
   evidence fields; this checks delivery, not JavaScript execution. Keep existing
   release workflows and MCP assertions. RED: missing `.mjs`, HTML fallback,
   redirected/external assets and oversized bodies must fail. GREEN: complete
   delivery and existing project-path tests pass; run a source-built binary smoke
   without claiming it is a published release.
2. **Selected-span timing (first phase 23 slice).** Add a pure bounded
   `AnalyzeSpanTiming(selected, spans, truncated)` calculation in
   `internal/investigation/span_timing.go`, using only the existing same-snapshot
   `TraceDetails.MapSpans` (at most 500). Show direct-child interval union,
   overlap, unaccounted observed time and the five longest direct-child spans
   in a collapsed native disclosure on the selected-span inspector. Reuse normal
   span links and server-rendered styles; no extra SQL, protocol, database schema,
   write-side aggregation or JavaScript dependency. Preserve nanosecond precision;
   invalid timestamps/parent cycles or children outside their parent suppress
   exact attribution. Truncated input suppresses unaccounted/overlap totals.
   Always label retained-only coverage and exclude links/asynchronous causality,
   CPU attribution and root-cause claims. RED: nested/parallel, zero-duration,
   malformed, clipped, missing and >500-span input plus unsafe operation text.
   GREEN: model and web tests, existing Go/static checks and targeted browser/race
   validation where available. Record actual limitations; do not claim the rest
   of phase 23 or a client-side load-test percentile is implemented.

Task status (validated locally 2026-12-07):

- [x] Extend release-smoke asset delivery validation and wire it to the archived
      Linux snapshot binary in CI. Eleven Python checks passed, including
      missing modules, HTML fallbacks, redirects, unsafe URLs and byte/count caps.
      A Windows source-built `dev` binary passed demo, project-pinned MCP setup
      and six-asset delivery checks; this is not a published-release validation.
- [x] Add selected-span observed timing to the existing inspector, with interval
      union, overlap, top-five child links and qualified unavailable states.
      Model and SQLite-backed web tests cover malformed/truncated data, nested
      and parallel calls, safe rendering and navigation context.
- [x] Full Windows Go tests, vet, staticcheck, `go mod tidy -diff`, actionlint,
      17 existing Node checks and `git diff --check` passed. Linux Docker race
      passed for investigation (1.027 s) and web (58.325 s), using complete
      tracked source/assets plus the new source files, four CPUs and 3 GiB.
- [x] Chromium checks passed in light/dark themes at nine widths from 320 to
      1440px, including native keyboard disclosure, child navigation, overflow
      and existing no-script flows. The initial launch required installing its
      missing test browser. The initial layout attempt also found an old OTel
      test selector included the new intentionally collapsed panel; scoping that
      assertion to OTel panels preserved both checks and the full rerun passed.
      Visual checks of 320px light and 1440px dark timing panels found no overflow.
- [x] Independent read-only code review found no actionable issue. No ingest
      query/schema, writer policy, dependency or privacy retention change.

The new pure calculation's 500-child Windows/amd64 microbenchmark (i7-8750H,
1,000 iterations, three samples) measured 247,300–272,252 ns/op and about
145,630 B/op. This is bounded calculation cost, not end-to-end latency or an
ingest speedup. No native/hosted benchmark baseline was changed.

The custom test report has not been supplied, so phases 21–22 and producer
adapters remain input-dependent. Offline handoff (phase 24) is not selected in
this slice. Remaining native/platform, released-Action and participant gates
are still open; this validation does not complete all of phase 20 or phase 23.

### Next execution slice: timing comparison and explicit child categories

Accepted by the user's continuation request on 2026-12-07. Preserve the current
checkout and all previous changes; no commits, push or workflow dispatch.

1. Extend the existing bounded comparison projection with parent ID and integer
   start/end timestamps plus an explicit position-known flag. Timestamps are
   already selected; add only the parent column. Do not fetch attributes/events,
   add queries or change the one-read-snapshot transaction. Add
   `AnalyzeComparisonTiming(entry, spans, retainedCount)` in investigation as a
   bounded adapter to the existing interval calculation. Missing positions,
   absent entry, malformed intervals and partial snapshots remain qualified.
2. Show root-span coverage/overlap/unattributed time side by side on Compare
   traces, with each example's own availability. These are two observed examples,
   not a performance distribution or proof of a regression/fix. Add no percentiles
   or timing-based CI policy. Retain reader fallback and manual baseline semantics.
3. Label the five long children using span kind and retained protocol attributes.
   Only CLIENT spans can be called HTTP/DB/RPC clients; missing/conflicting
   markers stay unknown/mixed. Accept semantic key aliases but do not infer
   types from operation text, display raw marker values or widen retention.
4. RED/GREEN tests: parallel intervals in both examples, separate partial scope,
   unavailable older-reader positions, zero/malformed time, ambiguous protocol
   keys, strict-mode missing attributes, safe HTML and retained navigation.
   Run affected/full Go checks, responsive browser checks and targeted Linux race;
   record actual outcomes. No writer, schema or ingest changes.

Existing `web/bundle.go` already transfers a failure group and its traces. Phase
24 would extend that with run/test context, not recreate it. Its test context and
the phases 21/22/25 custom producer still require an actual report fixture.

Status: implemented and validated locally on 2026-12-07:

- [x] Add bounded same-snapshot parent/position projection with explicit legacy-
      reader availability and unchanged JSON fields. Model and SQLite-backed web
      tests passed for parallel intervals, separate partial scope, missing entry/
      positions, zero timestamps and safe rendering.
- [x] Add native side-by-side observed timing and explicit CLIENT protocol labels.
      Tests cover current/legacy keys, missing/invalid/conflicting markers,
      non-client kinds, operation-name non-inference and no raw marker display.
- [x] Full Windows Go suite, vet, staticcheck and module consistency passed.
      Linux Docker race passed for investigation (1.021 s), web (65.969 s) and
      targeted SQLite comparison/baseline tests (36.256 s). The remaining SQLite
      race suite was not rerun because this slice changes only its bounded
      read-only comparison projection, not ingestion or maintenance.
- [x] Chromium passed light/dark and nine viewport widths (320–1440px), including
      native keyboard opening, responsive comparison cells, category provenance
      and no-script comparison. The initial new HTTP assertion exposed missing
      method data in the synthetic fixture; adding the explicit method preserved
      the intended unknown-protocol behavior rather than adding name inference.
      Mobile comparison and dark inspector captures were visually checked.
- [x] Independent read-only review found no actionable issue. No additional SQL
      queries, write-side work, schema, privacy policy, dependency or CI failure
      policy was introduced. No commit, push or hosted job was performed.

The new `BenchmarkTraceComparisonTiming100K` reuses the existing 100,000-trace /
500,000-span fixture and adds two five-span probes with valid containing root
intervals. The historical fixture's roots end before their children, so the
initial benchmark correctly reached the timing-anomaly guard; that failed
measurement is not reported as latency evidence. The corrected benchmark passed
100 iterations on local Windows/amd64 (i7-8750H): 2,384,321 ns/op, 43,047 B/op,
732 allocations/op. It measures the snapshot query/projections plus both timing
adapters, excluding fixture construction and HTML/HTTP. It is one local mean,
not p95, a before/after gain or hosted-runner evidence. The existing fixture and
benchmark baseline remain unchanged. No further tuning was selected.

### Phase 24 execution slice: offline run evidence packages (accepted 2026-12-07)

The user requested other phases after committing `cdd1d93`. Implement a local,
opt-in handoff of existing `geko run --report` artifacts; no custom test-result
format, receiver, database, network fetch or replay is added. Keep commit ownership
with the user. The missing producer fixture still gates phases 21–22/25.

- [x] Add `geko evidence preview --from REPORT`, `pack --from REPORT --out NEW`
      and `inspect --from PACKAGE`, with `--json`. Preview/pack accept
      `--redaction strict|best_effort` (strict default). No config/credentials are
      loaded by these offline commands. Pack refuses any existing output path;
      it never deletes or replaces user data. Write the manifest last so failed
      I/O cannot create a valid-looking package. Incomplete new output may remain.
- [x] Add focused CLI/build/inspection files under `cmd/geko`, reuse
      `ValidateRunSnapshot`, `CompareRunSnapshots`, the bounded OTLP restore parser
      and `EncodeTraceJSON`. An in-memory span sink validates/sanitizes one trace
      at a time; no SQLite writes. Limit to 25 trace files, 4 MiB per trace,
      2 MiB snapshot, 64 KiB report metadata, 5 MiB optional comparison and
      64 MiB total output; manifest at most 128 KiB. Pack buffers bounded output
      before creating the destination; preview retains only digests/metadata.
- [x] Canonicalize only run.json/report.json, optional comparison.json, selected
      `traces/<canonical-id>.json` and a generated README.md. Ignore unrelated
      source files and never copy an arbitrary source Markdown/config file.
      Recompute comparison classifications from its two validated snapshots.
      Reject filename/trace-ID mismatches and inconsistent run/report IDs/counts.
      Unavailable reports keep unknown counts; partial trace files stay partial.
- [x] Manifest `geko.evidence/v1` records run ID, capture/creation context,
      declared collection/report states, exported count, redaction, canonical
      relative filenames, bytes and SHA-256. Coverage is retained-only, run
      membership report-declared, test results not included. Trace redaction is
      reapplied; run metadata remains as captured. Checksums do not authenticate
      authors, prove privacy or establish workload/exporter completeness.
- [x] Access files through `os.Root`, reject symlinks/nonregular files and bound
      directory enumeration. Inspect permits only declared fixed-format paths,
      verifies every raw checksum/size, rejects extra package files and validates
      semantic IDs/OTLP against the same captured bytes. Comparison candidate
      metadata must equal the packaged run snapshot. It reports integrity verification, never privacy
      verification. No automatic restoration or new zip/archive parser.
- [x] RED/GREEN: command preview/pack/inspect round-trip, strict message removal,
      omitted private/active source files, unknown versus zero, optional comparison
      recomputation, existing output preservation, mismatched IDs, modified files,
      unsafe manifest paths, oversized input, symlinks and cancellation. Then
      full Go/static checks, focused Linux race and one independent review.

Validation (2026-12-07): initial public-command tests failed with the missing
command before implementation. The same-ID/conflicting comparison-candidate
regression failed before its consistency fix and passed afterward. Final
`go test ./... -count=1 -timeout=5m`, `go vet ./...`, Staticcheck v0.7.0 and
`go mod tidy -diff` passed. All 11 evidence tests passed with Linux `-race`,
including the two symlink cases skipped on Windows due to missing privilege.
A freshly source-built Windows binary completed preview/pack/inspect on a
synthetic unavailable report, preserving `listed_failures: null`, without
loading a deliberately nonexistent config. CLI tests separately use an actual
SQLite run snapshot and standalone OTLP trace fixture. The independent read-only
review found the comparison consistency gap; its fix was re-reviewed with no
remaining important findings. No UI/performance/released-binary claim is made.

Status: this offline run-report slice is implemented and verified in source;
it does not complete test-result selection or automatic package restoration
in the full phase 24 proposal. Real producer output still gates phases 21–22/25.
No commit, push or hosted workflow was performed.

### Phase 25 execution slice: reproducible packaged walkthrough (2026-12-07)

Reuse `scripts/agent-walkthrough.py` and its synthetic two-case Go workload.
Add opt-in `--package-evidence` after each completed phase. Run the real offline
preview/pack/inspect CLI with strict defaults, a new sibling `<phase>-package`
directory and the existing isolated environment. Save a summary under the report,
not inside the package. Require matching run ID, report counts/status, strict
policy, expected comparison presence and successful integrity verification;
never treat privacy as verified. Propagate errors/timeouts, preserve artifacts,
and leave the existing no-flag behavior unchanged. Do not automate the source
repair or represent this as a new coding-agent/participant investigation.

- [x] Add `scripts/test-agent-walkthrough.py` tests for success, failed command,
      inconsistent run/count/policy and missing integrity verification; observe RED.
- [x] Implement packaging helper and optional flag, then rerun the tests.
- [x] Run baseline, manually repair only scratch quote.go, then verify with the
      same test workload using a fresh source-built binary. Inspect both packages
      and ensure failure count 1 -> 0 remains separate from partial comparison.
- [x] Update walkthrough/CLI docs and changelog; independent review and relevant
      script/Go checks. Record results without claiming a new release or study.

Validation (2026-12-07): six Python contract tests passed after initial RED
(missing helper). The existing eleven release-smoke tests passed with loopback
permissions; their initial sandbox run was blocked by WinError 10013. A fresh
source-built binary completed both phases with real SDK exports/run/MCP checks.
Baseline `6f3ba8a8d4930d80318ac794d78b60e8`: child exit 1, two tagged traces,
one failing trace and one packaged trace. After manually restoring only the
scratch quote.go, verify `a08a87f9e2fd9c3a618878c0b2cf9f7f`: child exit 0,
two tagged traces, zero failing trace files, recomputed comparison included.
Both workload hashes match (`9158aabd656f6ce62e13208aca016f186ab9f37361d0bca0823572ceab658757`).
Both packages passed integrity checks, privacy remained unverified, and the
comparison remained `partial` / `not_observed`. Explicit checks confirmed that
command output, source and MCP transcripts were not included. Independent
read-only review found no actionable defects. Generated artifacts remain under
ignored `bin/phase25-packaged-walkthrough/`; no hosted workflow or release ran.

Relevant Go checks (`go test ./cmd/geko ./examples/agent-investigation
-count=1 -timeout=3m`) passed. A separate real baseline without the new flag
preserved child exit 1 and created neither a package nor a package summary.

This completes only the synthetic packaged-demo slice, not the external adapter,
real-project/participant study or publication/adoption gates in phase 25.

### Agent-informed continuation (2026-12-07)

Product, architecture and validation agents reviewed phases 20–25 against HEAD
`05d2005`. Preserve the user's commit ownership; no push, release or workflow
run is authorized. The current tree started clean. Reuse existing CLI, reports,
inspection, Action and study harnesses rather than create parallel systems.

| Order / phase | Concrete deliverable | Acceptance / dependencies |
| --- | --- | --- |
| Implemented / 24 | Existing `compare-runs` accepts verified package directories, alongside IDs and run.json files | Verify every package artifact; compare the snapshots from the exact checked bytes; preserve partial/unavailable and existing JSON schema. No config/DB/network for two packages. |
| Implemented / 20 | Browser check on the same extracted snapshot archive | Pass checksummed Linux archive to the existing browser job, verify/extract and record archive/binary digest+version; reuse browser-checks.mjs. Snapshot execution is separate from published/native evidence. |
| Implemented / 24 | Human-readable inspect summary | Explicit integrity result, capture time, unknown versus zero, truncation and comparison presence; JSON unchanged. |
| Next / 20 + 24 | Opt-in evidence package in the existing Action | Default off; strict preview/pack/inspect; only verified package uploaded when opted in; unavailable/not_requested status and no raw fallback; preserve test exit code. Requires compatible source/new binary, not v0.2.0. |
| External / 20 | Installation and actual-project evidence | Existing release validation matrix, native platform records, monolith and multi-service trials; measured task results. Do not substitute source/synthetic checks. |
| Input-gated / 21 | One form-test result -> explicit trace correlation CLI pilot | Inspect real sanitized producer output first; versioned bounded case/attempt/outcome contract; keep declared verdict, observed evidence and unavailable telemetry distinct. No request execution or raw bodies/headers. |
| After 21 / 22 | Case-aware comparison | Stable case/attempt identities, selection/workload/context compatibility; distinguish skipped/unexecuted/unavailable from passing. No inferred fix. |
| After 21 / 23 | Slow client attempt -> cited server sample | Separate client latency from span duration; preserve timing limits and sampling qualifications. Existing span timing is already implemented. |
| Deferred / 24 | Package restoration or selected test results | Test results depend on 21. Restoration needs explicit auth/write/duplicate/partial-import/provenance design; no auto-restored run membership. |
| Conditional / 25 | One external adapter + actual adoption | Select producer from inspected demand, reuse 21 contract, real five-participant study; synthetic demo already done. No stars/usage guarantee or silent telemetry. |

Decision: product review prefers Action integration for CI reach; architecture
review prefers offline comparison for the smallest independently verifiable
continuation. Validation review identifies the remaining split between the
archive smoke binary and separately source-built browser binary; prioritize
checksummed-archive browser wiring next, without a second harness. Implement
package-directory comparison first using the existing command (rather than another compare subcommand), then plan Action integration
with separate failure/compatibility handling. Bulk restoration/UI is larger and
adds writes; arbitrary run.json alone does not verify the whole package.

Implementation plan (writing-plans / executing-plans / TDD):
- [x] Add `cmd/geko/evidence_compare_test.go`: two packages, mixed snapshot/package,
      same IDs, tampered artifact on either side, plain directory rejection,
      unavailable counts, no config access and cancellation; observe RED.
- [x] Refactor `evidence_inspect.go` into a shared verified reader returning the
      manifest and typed snapshot from checksum-verified captured bytes. Keep
      `inspectEvidence` wrapper/output stable; release bulk data before next side.
- [x] Route directory sources in `compare_runs.go:loadRunSnapshot` through that
      reader. Keep ID/file/server behavior and CompareRunSnapshots/Markdown/JSON.
      Retain all existing package count/size/path/semantic checks; never inspect
      then reopen run.json. Process the two packages sequentially.
- [x] Document source-only package usage and capture-time limitations, run focused
      and full Go/static checks plus a source-built demo package comparison, and
      obtain independent read-only review. No new benchmark claim or DB write.

Validation (2026-12-07): initial package comparison tests failed on unsupported
directory reads before implementation; focused tests passed after routing through
the verified reader. `go test ./... -count=1 -timeout=5m`, `go vet ./...`,
Staticcheck v0.7.0 and `go mod tidy -diff` passed. Linux focused `-race` passed
15 top-level tests, including both symlink cases unavailable on Windows. The
source-built binary compared the previous synthetic baseline/verify packages
without a server or valid config, preserving `partial` / `not_observed` and the
existing JSON schema. Independent review found no important defects; its help
banner encoding cleanup was applied and focused CLI tests rerun successfully.
No commits, release/hosted workflow, schema or writer changes were performed.

### Phase 20 continuation: archive-backed browser checks (2026-12-07)

Use the Linux/amd64 archive produced and checksum-checked by `release-snapshot`
in the existing Playwright browser job. Keep source workspace unit tests, but
remove its second Go build. Pass archive + checksums through a dedicated job
artifact, verify/extract in the browser job and run the existing harness.

- [x] Add stdlib Python contract tests for archive checksum mismatch/missing or
      duplicate entry, binary mismatch, version mismatch and provenance output;
      observe RED before implementing `scripts/snapshot-provenance.py`.
- [x] Verify SHA-256 of the archive against checksums, match the extracted binary
      against the regular root `geko` archive member, then check its version is
      the archive version and linux/amd64. Record archive/binary digests, version,
      commit and `ci_snapshot` scope; no browser-success claim from provenance.
- [x] Wire `needs: release-snapshot`, upload/download the same archive and checksum
      file, use Python in the existing Playwright container, preserve browser
      screenshots/results and add provenance beside them. No workflow dispatch.
- [x] Run helper/smoke/workspace tests and a local archived-binary browser check
      where supported; record source/local snapshot vs hosted/released evidence
      separately. Independent review, documentation and no commit/push.

Validation (2026-12-07): initial helper tests failed because the implementation
was absent. Seven helper tests now pass, including a real-version regression:
the local archive check first rejected the genuine multi-line version/VCS output;
a failing test reproduced it and the verifier now checks only the first-line
version header. Six existing walkthrough tests, eleven release-smoke tests and
four workspace unit tests passed. CI YAML parsed and the browser job has no
source rebuild. Independent read-only review found no important defects.

A Linux/amd64 source build stamped `0.2.0-SNAPSHOT-local-validation` was packed
locally with Python tarfile (not GoReleaser or a published archive), checksummed,
extracted in `mcr.microsoft.com/playwright:v1.56.1-noble`, and checked against its
archive member and real version output. The unchanged browser harness completed
with exit 0; screenshots, log and provenance remain under ignored
`bin/snapshot-browser-validation/`. Initial image download was slow; a cached
retry completed before the actual browser run. This validates the local archive
consumer path, not a hosted upload/download job or a released/native platform.
No workflow was dispatched, release published, commit made or user data changed.

### Phase 24 continuation: readable evidence summaries (2026-12-07)

Implement the previously selected CLI presentation slice using existing typed,
validated metadata. Preserve all JSON keys/values and artifact bytes. Show UTC
capture/package timestamps, listed failures (unknown vs numeric), exported files,
truncation, optional comparison presence, payload bytes, explicit integrity and
privacy status. Preview/pack do not claim successful package inspection; only a
successful inspect says verified. Retain privacy/authorship and retained-only
qualifications; no relative-age claims, metadata labels or additional I/O.

- [x] Add public-command regressions for unknown vs zero, inspection vs preview/
      pack guarantees, timestamps, truncated capture/comparison presence and
      failure-before-output; observe RED before changing text output.
- [x] Extend the existing text branch in `cmd/geko/evidence.go`, keeping JSON and
      verifier/package construction unchanged. Reuse existing bounded fixtures.
- [x] Run focused/full Go tests and static checks, verify actual binary output
      against previous demo packages, update documentation and obtain a read-only
      independent review. Preserve all earlier uncommitted work; no commit/push.

Validation (2026-12-07): both new public-command regressions failed before the
text changes and passed afterward. Focused evidence/package-comparison tests,
`go test ./... -count=1 -timeout=5m`, `go vet ./...` and Staticcheck v0.7.0
passed. The source-built binary inspected the earlier actual SDK failing-trace
package (listed failures 1) and synthetic unavailable package (unknown, zero
exported files) without a valid config or running server. JSON regressions
passed; package bytes and verification logic were not changed. Independent
read-only review found no important defects. No browser/race run was needed for
this local text-only branch; no hosted/release/commit action was performed.

### Product direction and sequencing

The proposed outcome is: **connect a surprising test result to backend evidence,
then inspect what changed in the next run**. The target remains a developer
working locally or in an isolated development/staging environment.

Three directions were considered:

| Direction | Benefit | Tradeoff | Recommendation |
| --- | --- | --- | --- |
| More general observability features | Familiar dashboards and more signals | Broader storage, operations and UI scope; weak evidence of demand here | Defer |
| Built-in API fuzzing, load generation and security scanning | One executable starts the entire workflow | Separate test engines, assertion semantics and target execution policy; duplicates established tools | Defer |
| Correlate external test results with existing trace/run evidence | Directly serves the user's form-testing workflow; reuses current investigation paths | Needs an explicit result contract and reliable trace correlation | Pilot first |

This is a workflow hypothesis, not a claim that competitors cannot correlate
tests and traces. k6 already documents request trace context and trace-ID
metadata; Schemathesis documents structured report outputs; Playwright has its
own test trace viewer. Geko should integrate narrowly rather than reproduce
these tools. Official references, checked 2026-12-07:

- [k6 HTTP instrumentation](https://grafana.com/docs/k6/latest/javascript-api/jslib/http-instrumentation-tempo/instrumenthttp/)
- [Schemathesis report configuration](https://schemathesis.readthedocs.io/en/stable/reference/configuration/#reporting)
- [Playwright Trace Viewer](https://playwright.dev/docs/trace-viewer)
- [OpenTelemetry sampling](https://opentelemetry.io/docs/concepts/sampling/)

| Phase | Priority | Deliverable | Dependency / decision gate | Indicative engineering effort |
| --- | --- | --- | --- | --- |
| 20 | P0 | Trustworthy packaged release and real-project trial | Existing validation workflows; record actual outcomes | 2–4 days plus external platform/participant availability |
| 21 | P1 | One form-test result linked to backend trace evidence | Real sanitized output from the user's test tool | 4–7 days after agreeing its contract |
| 22 | P1 | Compare declared cases and observed evidence across runs | Phase 21 and stable case identity | 3–5 days |
| 23 | P2 | Explain observed time distribution in a slow request | Repeated user need; phase 21 only for test-result links | 5–8 days |
| 24 | P2 | Portable investigation package | A user actually needs to hand an investigation to another person/agent | 3–5 days |
| 25 | Conditional | One additional external-tool adapter and measured adoption | Phases 21–22 prove useful; select one real producer | 2–4 days per adapter, plus participant sessions |

Effort ranges are planning estimates for one engineer, including relevant tests
and documentation, not delivery dates. Re-estimate after inspecting real input.
Do not implement all phases as one release or run every phase in parallel.
The five-developer study remains a real-participant gate; start recruitment in
phase 20 and use observed problems to select UI changes throughout the sequence.

### Phase 20: close release and real-project confidence gaps

**Outcome:** a developer can install the advertised package and investigate a
failure in their own application, without relying on a source checkout.

User feedback (2026-12-07): Geko worked well in the user's test project. Count
this as one user-reported successful trial. Its topology, time-to-evidence and
packaging/platform coverage were not supplied; do not infer the second project
trial or participant study from this report.

- [ ] Use the existing release-validation workflow and smoke scripts to close
      outstanding native macOS, Scoop and released-Action evidence gates. Record
      version, platform, checksums and actual results; do not claim an unrun job.
- [ ] Validate complete packaged assets, including `.mjs`, against the same
      binary used for smoke/browser checks. Existing asset tests already caught
      the earlier disposable-copy omission: fix the copying/build procedure,
      rather than add a second test for the same assertion. Avoid extension-
      filtered source copies; keep source and release-artifact evidence separate.
- [ ] Trial two actual projects: one monolith and one multi-service application.
      Check namespace/environment identity, explicit exporter flush, correct
      failure/expected-error handling and trace-to-run association. Record
      blockers and time to the first useful evidence; no production incident
      or participant result should be inferred from synthetic fixtures.
- [ ] Continue the existing nightly benchmark with commit/harness/workload
      provenance. Compare repeated runs on the same commit before attributing
      changes to code. Keep the current baseline, regression threshold, FULL
      commits and bounded admission. Do not create a new tuning loop.
- [ ] Recruit the existing five-developer study and collect initial tasks before
      choosing additional navigation/filter changes. Stars and page views are
      not substitutes for task completion or repeat use.

**Acceptance:** tested installation paths are documented individually; a packaged
browser check loads all required assets; both real-project trials have recorded
outcomes and remaining blockers. Partial platform coverage remains explicitly
partial. Reuse `release-validation.yml`, `release-smoke.py`, `browser-checks.mjs`,
the current benchmark and study harness instead of introducing parallel systems.

### Phase 21: test-case evidence pilot

**Outcome:** select a surprising result from the user's form-test tool and open
the relevant backend evidence, including a successful HTTP response with child
error evidence. Geko does not generate requests or execute security payloads.

- [ ] Obtain one sanitized real report and confirm whether the producer can
      emit stable case/attempt IDs, expected versus actual outcomes, client
      durations and explicit trace IDs. This input has not yet been supplied.
      Do not promise an automatic adapter before seeing it.
- [ ] Define a versioned, bounded test-result contract alongside the existing
      `run.json` snapshot, without silently changing that snapshot's semantics.
      Candidate fields: producer/version, run ID, case ID, attempt ID, scenario
      category, method/route template, declared expectation/result, client
      duration, time and zero or more trace IDs. Keep producer-reported verdicts
      distinct from independently observed trace facts. Raw bodies, headers,
      cookies, credentials, full URLs and executable assertion expressions are
      outside the initial contract.
- [ ] Begin with local file validation and a CLI/JSON joined report. Reuse run
      filters, point trace lookups and existing evidence models. Do not add an
      ingest-time table or public upload endpoint for the pilot. Exact caps and
      interfaces must be fixed in its implementation plan after the real fixture
      is inspected; enforce bounds while decoding, not after huge allocations.
- [ ] Design correlation explicitly. Propagated trace context can connect client
      and server spans, but `traceparent` does not carry `geko.run.id`, and run
      resource attributes do not automatically reach an already-running server.
      Prefer explicit trace IDs and an instrumented runner/client where feasible.
      Time/route similarity alone must not create a claimed match. Any new OTel
      attributes need an explicit retention/privacy decision.
- [ ] Separate assertion outcome, telemetry evidence and observation availability.
      Expected 400 with actual 400 can pass while still showing backend evidence;
      actual 500 versus expected 400 is an expectation mismatch; HTTP 200 with an
      exception is observed evidence, not automatically a failed test. A 500 is
      not proof of a vulnerability. No trace means unavailable evidence, not pass.

**Acceptance:** one real form-test workflow and deterministic fixtures cover an
expected rejection, unexpected 500, successful response with child exception,
timeout without a trace, delayed arrival, duplicate case IDs/attempts and multiple
traces. Malformed/oversized reports are bounded; strict redaction and auth rules
remain intact. The original test process exit code is preserved. Measure case-
to-evidence navigation before adding a dedicated page or sidebar item.

### Phase 22: case-aware comparison across test runs

**Outcome:** compare the same declared scenarios before and after a change,
without interpreting a smaller test selection as a fix.

- [ ] Match stable case IDs and attempts, not translated titles or exception
      messages. Show unchanged, newly failing, passing in the candidate,
      not executed/skipped and unavailable observations separately.
- [ ] Compare declared test selection, relevant producer/configuration profile,
      application/environment and workload fingerprint before presenting a
      like-for-like delta. Explicitly list changed/missing scenarios. A matching
      manifest is a producer claim, not proof that every request was exported.
- [ ] Keep test outcomes distinct from the existing retained-only run-group
      comparison. Do not relabel `not_observed` as resolved or remove its `partial`
      qualification. Evidence links may be unavailable after retention/eviction.
- [ ] Present client-duration deltas separately from server-span durations.
      Show counts, retries, warmups and load settings when reported. Do not infer
      p95 or statistical confidence from one request per case.
- [ ] Extend the current CLI/API/MCP comparison and Action report incrementally;
      reuse authorization and bounded snapshots. Add an opt-in CI failure policy
      only if explicitly requested later, not as a side effect of importing tests.

**Acceptance:** changed selection, skipped cases, retries, differing environment,
missing baseline, stale/evicted traces and incomplete producer reports never
become an automatic improvement claim. Repeat one actual failing-case → source
change → repeated-case comparison and report the outcome without claiming a
general proof of correctness or security.

### Phase 23: observed time distribution for slow requests

**Outcome:** reduce the manual work of reading a waterfall to identify which
observed operations occupy time in a slow request.

First implementation slice (2026-12-07): selected-span interval coverage,
overlap, unattributed observed time and direct-child links are implemented and
validated as recorded above. The continuation adds root timing comparison and
explicit retained protocol labels. Neither slice implements a causal critical
path, client load-test reports or the full phase scope.

- [x] Prototype a read-only explanation in the existing trace/compare view:
      longest observed operations, downstream-call intervals, overlap and
      unattributed time. Use explicit span/resource attributes for classifications;
      do not infer a database call from arbitrary operation text.
- [x] Avoid double-counting parallel/nested spans. Missing parents, asynchronous
      links, clock anomalies and truncated span sets must qualify or suppress
      calculations. Unattributed wall time is not CPU time, lock time or proven
      application processing. Do not claim a causal critical path without evidence.
- [ ] For a test result, link client-reported slow attempts to sample traces.
      Client latency includes effects absent from a server span; sampling means
      retained traces do not represent the complete load-test distribution.
- [x] Reuse the bounded one-snapshot comparison and existing pagination first.
      Do not add per-span write-side aggregates or widen existing graph limits
      before profiling a demonstrated query bottleneck.

**Acceptance:** sequential, parallel, nested, async, missing-parent and partial
fixtures preserve stated timing semantics. A user can reach the cited span from
each explanation. Measure query latency and memory on the existing large fixture;
apply the stability-first acceptance boundary rather than a new absolute-ms target.
Proceed only if trial/study users repeatedly struggle with the current waterfall.

### Phase 24: portable investigation package

**Outcome:** hand another developer or agent a bounded record of an investigation,
with enough context to understand its limitations after the live data expires.

- [ ] Compose the existing OTLP JSON export and Markdown/JSON run reports with
      selected test results, comparison context, timestamps, provenance and a
      versioned manifest. This extends current exports; it is not a new trace
      export implementation or a general attachment store.
- [x] Start with a local directory of bounded files and explicit export preview.
      Do not export auth/configuration secrets, arbitrary filesystem paths, raw
      test payloads or extra unretained attributes. Best-effort redaction remains
      best effort; never promise a secret-free archive.
- [ ] If restoration is added, validate versions, IDs, total bytes/counts and
      relative paths before import. Reject traversal/symlink escapes and active
      content. Checksums detect modification; they do not authenticate the author.
      Imported text remains untrusted for HTML rendering and MCP consumers.
- [x] Preserve capture-time partial/missing states and the distinction between
      a recorded observation and a current server link. No automatic network
      fetch, request replay, code execution or ticket publishing.

**Initial source slice:** offline run-report preview/pack/inspect is implemented
(see the execution record above). Test-result selection and automatic package
restoration remain proposed; standalone trace restoration uses the existing UI.

**Acceptance:** round-trip selected evidence without adding excluded data;
malformed packages fail safely; strict-mode exports keep their existing privacy
semantics. An offline reader can identify test outcome, observed evidence and
what is unavailable. Build only after a concrete handoff need is recorded.

### Phase 25: one external adapter and adoption evidence

**Outcome:** prove the workflow serves users beyond the first custom test tool.

- [ ] Select one producer from actual demand. k6 is a candidate for explicit
      trace-ID correlation; Schemathesis is a candidate for structured outcome
      import. JUnit alone does not guarantee trace IDs or one record per generated
      request, and a Playwright `trace.zip` is not an OTLP distributed trace.
- [ ] Normalize through phase 21's contract, not tool-specific database schemas.
      Use explicit setup and versioned example fixtures. Keep optional tooling
      outside the Geko binary and do not create a generic plugin runtime.
- [ ] Run the existing study with real participants: find a surprising test,
      reach backend evidence, compare a repeated scenario and explain missing
      data. Record success, time, navigation and incorrect conclusions; repeat
      selected tasks after a supported improvement. Agent reviews cannot complete
      this gate or establish developer preference.
- [ ] Ship one reproducible, clearly synthetic demonstration and a short technical
      article based on the recorded workflow. Track voluntarily reported installs,
      first useful evidence and repeat use separately from stars. No usage
      telemetry is enabled by default and no visibility or star outcome is promised.

**Acceptance:** another developer completes the documented workflow with one
external producer; the five-participant observations are recorded honestly.
Use those results to select the next feature, rather than automatically building
every remaining adapter or redesign candidate.

### Release slices and decision rules

1. Close phase 20 evidence and collect the first report fixture.
2. Deliver the phase 21 CLI pilot as an opt-in source feature; validate it on
   the user's form-testing workflow before promising a released integration.
3. Add phase 22 only when case identity and comparison semantics are stable.
4. Select phase 23 or 24 according to observed investigation or sharing friction;
   neither is a prerequisite for the pilot.
5. Add one phase 25 adapter after the pilot proves useful; run participant work
   throughout, rather than waiting until all features are implemented.

Do not assign release numbers/dates before scope and validation are agreed.
Keep one independently testable change set at a time. Preserve the user's
commit ownership; proposals alone authorize no commit, push, workflow dispatch
or implementation. Subsequent user-authorized execution slices are recorded
above. Do not add a fuzzing/load/scanning engine, arbitrary replay,
logs/metrics backend, distributed storage, cloud multi-tenancy, automatic
remediation or unsupported AI root-cause claims to this sequence.

## Next phases after v0.2.0 (planned 2026-11-23)

The new release closes the preceding code review findings. The next objective
is to make one developer's repeated debugging workflow reliable across several
projects, then validate it with other developers. This section preserves the
original sequence; checked items below describe implemented work, while unchecked
items remain evidence gates or deferred proposals. There are no committed
release dates. Human study results must come from actual participant sessions.

### Release follow-through: before the next feature release

- [ ] Verify checksummed v0.2.0 archives, install scripts, `demo`, MCP setup
      from another directory and the Action using the released binary.
- [x] Update Scoop and Homebrew from the published v0.2.0 checksums.
      Windows installation/checksum, seeded demo readiness and MCP absolute
      paths were verified with the installed release. Linux/amd64 archive
      installation, MCP setup paths and seeded demo also passed in Docker on
      2026-11-24 ([record](benchmarks/2026-11-24-docker-validation.md)).
      Linux Homebrew public-tap installation, formula test and smoke checks also
      passed in Docker on 2026-11-27. Scoop, native macOS and the hosted release
      Action remain unverified.
- [x] Capture the Linux nightly baseline from the actual job (2026-11-24),
      with the artifact digest/provenance and regression-guard self-tests.
- [x] Repeat the large-database migration measurement on Linux. Schema 15→21
      passed with 400,000 traces / 800,000 spans: 32.44 s and 1.53× peak
      main-plus-WAL size, including interruption/retry and concurrent-reader
      checks ([record](benchmarks/2026-11-24-linux-upgrade-schema15-21.json)).
      Docker Desktop/WSL2, reconstructed fixture; retain the Windows record
      and do not treat different data/schema/hosts as a speed comparison.
- [x] Record one genuine agent investigation of an explicitly synthetic defect
      (2026-11-27): actual MCP evidence, fresh-context diagnosis, source fix and
      repeated workload/run comparison. See [walkthrough](agent-walkthrough.md).
      A public demo remains optional; no production incident or human-study result
      is inferred from this fixture.

Additional release evidence (2026-11-27): published Windows/amd64 and Docker
Linux/amd64 checksum/install/demo/dashboard/MCP setup passed; actual released
Windows SDK reporting and MCP protocol queries passed from another directory.
[The record](benchmarks/2026-11-27-release-validation.md) distinguishes each
outcome. A manually triggered [release-validation workflow](../.github/workflows/release-validation.yml)
prepares native macOS, Scoop and release-installed Action checks; Linux
Homebrew installation, formula test and release smoke also passed locally.
Those hosted/native/package-manager jobs are not claimed executed; no workflow
was dispatched and no branch was pushed.

The local release evidence identifies v0.2.0. Executed paths are recorded
above; unexecuted native platforms, Scoop and hosted jobs remain open gates.

### Phase 12: connect a real project and explain missing data

**Outcome:** a developer can distinguish an exporter configuration problem,
rejected telemetry, missing run attributes and an observed quiet application.

- [x] Extend Connect with an explicitly started 60-second observation window
      for a chosen namespace/service. Reuse receiver diagnostics; a bounded
      recent-commit cache separates live OTLP arrivals from imports and old
      database traces. No background network discovery or schema is added.
- [x] Show last observed telemetry, observed namespace/environment/version,
      matching run ID when present and relevant rejection reasons. Global
      rejections must remain global when credentials/service cannot be mapped.
- [x] Add real SDK examples for Go, Node.js, Python, Java and .NET in small
      batches. Each has a successful request, a failing request and explicit
      exporter shutdown/flush. Keep the existing synthetic wire examples.
      The real Go SDK example reads resource environment variables and tests
      application/run-ID filtering. Node/Python/Java/.NET examples make two
      loopback HTTP requests and drain exports before exit. All four passed
      the real-receiver smoke test locally on Windows; CI coverage is configured
      in `sdk-examples`. See [SDK examples](../examples/sdk/README.md).
      Real-SDK Connect tests cover wrong endpoint, wrong token, missing run ID,
      successful export and an idle service without inferring absent SDKs.

**Acceptance:** automated smoke checks for the examples; demonstrate wrong
endpoint, wrong token, missing `geko.run.id`, successful export and an idle
service. Lack of observed data must not be labelled proof that the SDK is
absent. Never expose token values or introduce automatic instrumentation.

### Phase 13: compare two runs and verify the observed fix

**Outcome:** after changing code, a developer or coding agent can compare
before/after evidence without manually reconstructing the two runs.

- [x] Add explicit baseline/candidate run comparison through the existing
      CLI, query API, MCP and report model. Reuse group keys and run IDs.
- [x] Present new, recurring and no-longer-observed groups, with retained
      trace counts and environment/service/version context for both runs.
- [x] Report missing run tags, incomplete reports and missing/evicted history
      as unavailable or partial. Do not automatically resolve groups because
      they were not observed again; zero failures does not prove a code fix.
- [x] Let the existing Action render the comparison when a baseline is
      explicitly supplied. Keep the child exit code; no automatic cross-PR
      baseline selection, new CI failure policy or separate artifact service.

Implementation uses bounded portable `run.json` snapshots and existing run-ID
indexes, with no new ingest-time ledger or schema. Results are always retained-
only, partial observations; Geko cannot reconstruct partial deletion or prove
SDK/workload coverage. The [comparison guide](agents.md#compare-two-runs) explains
the distinction. Local regression/browser checks cover the implementation;
the hosted SDK and explicit-baseline Action checks for commit `e60da6b` passed
on 2026-11-24 ([CI run](https://github.com/YunusEmreAlps/Geko/actions/runs/45254844980)).
A recorded source-linked code-change walkthrough of a deliberate synthetic defect
passed on 2026-11-27; see [the agent record](agent-walkthrough.md). This is an actual
agent investigation, not a production incident or participant study. New changes
after that commit still need their own hosted run.

**Acceptance:** tests for unchanged, introduced and absent groups, different
environments, zero exports, omitted run IDs and removed baseline history;
one recorded failing-run → code-change → comparison walkthrough. Bound any
new run metadata and account for it under the existing capacity policy.

### Phase 14: retain useful telemetry-budget history

**Outcome:** answer which service's accepted volume changed over time,
including across a Geko restart.

- [x] Persist compact hourly service totals in the existing SQLite store,
      with configurable history retention and bounded service rows.
- [x] Show comparable completed/partial windows and changes by service in
      the existing Budget page and CLI. Keep the current byte definition:
      normalized protobuf size before masking, not network traffic or billing.
- [x] Keep cardinality fingerprints ephemeral. Do not store raw attribute
      values or claim exact counts after tracking caps. Reports retain the
      current lower-bound and Other services disclosures.
- [x] Define crash semantics before implementation: periodic checkpoints
      must disclose possible loss of the latest interval; exact transactionally
      committed totals require measured ingest cost. Budget persistence must
      not silently change the acknowledgement contract or block trace writes.

Implemented as opt-in `history_days: 1–30` (default off), one-minute cumulative
session/hour checkpoints in schema 21. Restart aggregation excludes the live
session's saved copy. Gaps and partial hours suppress like-for-like deltas.
History yields to busy ingestion and skips near capacity; it may briefly
contend for the serialized writer but never changes trace acknowledgements or
evicts trace data. Its 1,024-record bound and discarded-record counter keep
coverage loss explicit. See [history semantics](telemetry-budget.md#optional-volume-history).

**Acceptance:** restart, partial-hour, counter-reset, overflow, retention and
capacity tests; paired enabled/disabled ingest measurements before choosing
the persistence approach. Exceeding a reporting budget still does not reject
telemetry. No general-purpose metrics backend or billing estimate.

### Phase 15: improve repeated investigation using observed feedback

**Outcome:** fewer navigation steps to evidence across several applications.

The user separately requested expert-led design improvements on 2026-11-24.
The [design review and implementation record](design-review-2026-11-24.md)
covers that authorized work: evidence density, mobile search, status semantics,
Budget, Connect and Settings hierarchy. Automated and visual checks passed;
these changes do not complete the participant study or its outcome measures.

- [ ] Run the existing five-developer study before selecting UI changes;
      record time to evidence, navigation steps and incorrect conclusions.
- [ ] Study-dependent candidates: dedicated environment/owner filters and any
      further navigation changes need participant evidence before selection.
      Application/service saved views and selected-span context were separately
      authorized and implemented in phases 15/17; do not duplicate them or mark
      the participant study complete based on automated checks.
- [ ] Select only improvements supported by the sessions. Preserve keyboard
      navigation, both themes, narrow layouts and explicit partial-data states.

**Acceptance:** repeat the same tasks after changes, publish the observations
without claiming statistical significance from five participants, and run the
existing browser/accessibility checks. No redesign solely for novelty.

**Readiness check (2026-11-24):** the [study harness](../scripts/usability-study.py)
and [facilitator instructions](competitive-research.md#facilitated-study) are
available. The [results sheet](usability-results.csv) still contains only the
assigned attempt order, with no participant observations. Automated tests and
agent reviews do not replace these sessions. Collect the sessions before
choosing changes or marking this phase complete. Both study fixtures passed
against the current Docker image and
Jaeger on 2026-11-24 ([record](benchmarks/2026-11-24-docker-validation.md));
this validates their data, not participant usability outcomes.

### Accepted implementation sequence (2026-11-27; local work completed below)

1. Extend the existing runtime manager to Budget reporting limits. Add an
   immutable reporting policy supplier; preserve counters, fingerprint seeds,
   session IDs, persisted checkpoints and collection/worker configuration.
   Bound service rows even after repeated rule changes. Test persistence,
   rollback, cross-editor revisions, historical reporting and admin/CSRF rules;
   then check responsive and no-script forms and concurrent use under race.
2. Add local named project/filter views and recent investigations, using the
   existing filter URLs. Keep browser-local state bounded, removable and
   explicit; avoid storing trace payloads or credentials.
3. Unify Connect, receiver, Collector and storage diagnostics, using existing
   diagnostics instead of adding a parallel collection system.
4. Improve success-baseline selection and operation comparisons, then record a
   source-linked agent investigation/fix/verification walkthrough.

Own-project trials and the five-participant study remain open validation gates.
These were the accepted implementation steps; their completed local results
and remaining external evidence gates are recorded below.

### Phase 16: dynamic settings (implemented supported scope 2026-11-27)

Requested on 2026-11-24. On 2026-11-25 the user explicitly requested starting
this phase; phase 15's participant sessions remain outstanding. Implemented
slices cover trace links, owner mappings, Budget reporting limits and controlled
operational policies. Listener, database and access-surface settings still require
a restart.

**Outcome:** administrators can change supported settings without restarting,
with clear application status and durable configuration.

- [x] Add a central runtime settings manager with validation, immutable
      snapshots, configuration revision checks and last-known-good behavior.
- [x] Persist supported UI edits atomically to the resolved YAML file,
      preserving comments. Retain `env > YAML > default`; environment-managed
      fields are locked with their source shown. Handle read-only mounts.
- [x] Apply trace links live through Settings and an admin-only API. Preserve
      unrelated YAML values/comments and show env locks, conflicts, persistence
      errors and successful application. Audit never records edited values.
- [x] Extend live editing to service/application owner mappings (2026-11-26).
      The admin form/API shares YAML locking, revisions and atomic replacement
      with trace links. Rules publish only after persistence, with environment
      locks, bounded input, safe YAML subtree checks and value-free auditing.
      Dashboard, HTTP MCP and notifications use one immutable owner source.
      CLI commands read YAML on startup; separate stdio MCP sessions must be
      restarted to reload their own configuration. No file watcher was added.
- [x] Extend the manager to Budget reporting limits (2026-11-27). Persist and
      publish immutable policies through the same revision/file-lock boundary.
      Keep counters, cardinality fingerprints, session IDs and checkpoint history;
      reports use current limits for live and historical hours. Bound service
      rows across repeated rule changes. Tracker enablement and collected attribute
      keys remain startup settings; history retention is now live as described below.
- [x] Add controlled reconfiguration for retention, size/full policies,
      checkpoint workers and notification schedules. Preview destructive
      retention effects; applying a smaller file limit does not compact it.
- [x] Redesign admission concurrency before making it live: replacing the
      existing channel while requests are active is unsafe. Apply privacy
      policy changes at export boundaries and disclose historical-data effects.
- [x] Keep listener addresses, database paths and access-surface changes
      restart-required initially. Existing token-file reload stays supported.
- [x] Require admin access, CSRF protection, safe audit records and explicit
      saved/applied/restart-required/error states. Secret values never appear
      in configuration responses or audit diffs.

The [live settings guide](configuration.md#live-settings) documents the current
scope, revision conflicts, filesystem restrictions and recovery. These checked
items apply to trace links, ownership, Budget reporting limits and operational
policies. Persistence, lifecycle and concurrent-update validation are summarized
in the completion pass below.

Local validation: the full Go suite, vet and targeted staticcheck passed.
Windows persistence and Linux `-race` checks covered concurrent runtime edits,
snapshots, trace writes and dashboard reads. Browser checks covered both themes
at seven widths, successful saves, immediate trace-link changes and recovery
from invalid form submissions. A new hosted CI run is still needed after push.

Ownership validation (2026-11-26): full Windows Go suite, vet, targeted
staticcheck and `go mod tidy -diff` passed. Linux Docker `-race` passed for
config, ownership, notifications and web. Tests cover concurrent editors and
lookups, failed-write rollback, restart persistence, comment retention,
environment locks, unsafe YAML and admin/CSRF/audit isolation. Existing MCP
sessions and notification instances observe published rule changes. Chromium
checks passed at nine widths from 320 to 1440px in both themes, including
ownership save, invalid YAML recovery and no-script save. The query/ingest
schema, Budget tracker and worker lifecycles were not changed. Independent
code review found no important issue. No commits or release were made.

Budget validation (2026-11-27): full Windows Go suite, vet, targeted
staticcheck and `go mod tidy -diff` passed. Linux Docker `-race` passed for
config, budget and web; the final source-attribution/concurrent-editor changes
were additionally retested for config and budget. Regression tests cover
counter/session/checkpoint preservation, historical limits, cardinality retention,
service-row bounds, three-editor revision conflicts, failed-write rollback,
restart persistence, YAML comments/shared aliases and locked-editor source labels.
Admin/CSRF/audit checks passed. Chromium checks passed at nine widths in both
themes, including mobile saves, invalid-input recovery and no-script saves.
Independent review's source-attribution finding was fixed and re-reviewed without
significant remaining findings. Existing uncommitted work was retained; no commit
or release was made at that slice. The later saved-view and operational
policy implementations are recorded below.

**Acceptance:** concurrent ingest plus configuration updates under `-race`,
invalid-update rollback, restart persistence, stale-edit conflicts, env locks,
read-only filesystem failures, admin/viewer isolation and worker lifecycle
tests. Do not claim atomic multi-component rollback until it is implemented
and tested; expose partial failures if any operation cannot be reversed.

**Scope boundary:** retain single-instance SQLite and durable ingest by default.
Distributed storage, production HA, logs/metrics storage, account management,
automatic remediation and unsupported root-cause claims are outside this plan.
MCP alone is not the differentiation; the target is a shorter, evidence-backed
path from a failing operation to a checked change.

### Phase 17: local project views (implemented 2026-11-27)

**Goal:** reopen recurring investigations without rebuilding project filters.
**Design:** reuse existing list URLs with browser-local preferences, scoped to
origin and signed-in identity/role. Save only application, service, evidence
service, time range, status, pins and group view/state. Omit text queries, protected
attribute digests, run/group IDs, cursor tokens and trace payloads. Keep the
normal server-rendered filters functional without JavaScript. No schema or API.

- [x] Add bounded URL/state helpers in `web/assets/workspace.mjs` and regression
      tests in `scripts/workspace.test.mjs`: same-origin list routes only, field
      allowlist, malformed/oversized storage, immutable updates and history caps.
- [x] Add a quiet Saved views disclosure alongside list filters, names up to
      64 characters and up to 12 views. Saving an existing name replaces it;
      provide individual removal and clear. Add an explicit resume link instead
      of redirecting users or changing their active filters automatically.
- [x] Add opt-in recent investigations: up to 20 trace IDs and visit times, no
      payload/title/exception storage; disabling clears them. Deleted/expired
      traces continue through the existing missing-trace page. Scope local
      preferences by the current signed-in identity and role; storage is a
      browser convenience, not an authorization boundary.
- [x] Test the real save/reopen/delete/resume flow, keyboard and long names,
      mobile overflow, unavailable storage and opt-in history in the existing
      browser harness. Add Node checks to CI, run Go checks, and request one
      independent review. Preserve prior uncommitted work; do not commit.

Validation (2026-11-27): full Windows Go suite, vet, web staticcheck,
`go mod tidy -diff`, formatting and Node workspace/action-report checks passed.
Chromium checks passed for saved-view controls at nine widths from 320 to
1440px in both themes, keyboard save, reopen/replace/remove/resume, safe text
rendering, storage-event updates across tabs, opt-in/deduplicated history,
missing traces, corrupt storage, denied reads/writes and the no-script filter
fallback. Independent review found no significant issue. Existing uncommitted
Budget/ownership work was retained; no commit, push or release was made.
The subsequent phase 18 completed the unified delivery diagnostics.

### Phase 18: evidence-led delivery diagnostics (implemented 2026-11-27)

**Goal:** answer where to check when a printed trace ID never reaches Geko.
Reuse the selected Connect observation, global receiver counters, bounded SQLite
status lookup and a value-only summary of the last manually requested Collector
inspection. Never attribute global/cumulative counters to the selected service,
never label a metadata read an integrity check, and never scrape a Collector
implicitly from Connect. Keep CLI `geko doctor` and existing diagnostic routes.

- [x] Add a small delivery view model and regression tests covering unknown,
      observed, waiting/ended, read-only, historical rejections, capacity with
      reusable pages and unavailable storage. Keep failure explanations generic;
      no paths, credentials, raw telemetry or Collector URLs in the shared summary.
- [x] Render four stages on Connect: selected-service observation, receiver,
      storage and Collector. Each shows evidence, scope and an actionable next
      step, with existing snippets/check-again behavior retained. Reuse query
      admission/timeouts for storage; failure must leave exporter setup readable.
- [x] Publish only timestamp/coverage/severity counts from explicit Collector
      checks; preserve a validated local Connect return context for refresh and
      sampling links. Show age and absence of a check; no polling or new workers.
- [x] Verify no implicit Collector requests, unavailable partial diagnostics,
      safe return URLs, cancellation/concurrent reads and responsive/no-script
      interactions. Update docs and obtain one independent review; do not commit.

Validation (2026-11-27): full Windows Go suite, vet, web staticcheck, module
consistency and Node checks passed. Linux Docker `-race ./web` passed. Tests
cover global/historical scope, missing observations, read-only ingestion,
capacity with reusable pages, partial diagnostic failure, no implicit Collector
requests, value-only source summaries, stale checks, safe local return links,
query admission and cancellation. Concurrent Collector checks/Connect reads
passed; the final cancellation guard was additionally tested with the full web
suite and vet. Chromium checks passed at nine widths in both themes, including
Collector return, native repeated checks and the no-script flow. Independent
review found no significant issue. No schema, receiver protocol or CLI doctor
behavior was changed; prior uncommitted work was preserved. No commit was made.
The subsequent phase 19 completed user-selected successful baselines.

### Phase 19: explicitly selected successful baselines (implemented 2026-11-27)

Reuse the existing one-snapshot comparison and its 500-span/100-group bounds.
Add an optional point-lookup baseline selector without changing the automatic
method or existing CLI/MCP callers. A selected baseline must satisfy the same
clean HTTP 2xx, unique server-entry, application/service/operation/namespace/
environment eligibility rules as automatic matching. Never substitute another
baseline for an invalid manual choice.

- [x] Add storage selection and read-only-reader forwarding, with regression
      tests for older clean successes, missing/ineligible/self choices, mismatched
      identities, source errors and bounded span facts in one transaction.
- [x] Add a native GET form on Compare traces; preserve safe results context,
      disclose manual versus automatic selection and show recoverable errors.
      Keep the current automatic comparison when no baseline parameter exists.
- [x] Verify manual selection, automatic reset, invalid/missing references,
      safe navigation, mobile and no-script flows. Update the investigation guide,
      run Go/browser checks and obtain an independent review. Do not commit.

Validation (2026-11-27): full Windows Go suite, vet, targeted staticcheck,
`go mod tidy -diff`, formatting and Node checks passed. Linux Docker `-race`
passed for SQLite and web. Storage tests cover explicit older successes,
identity/status/evidence incompatibility, source/baseline absence, span bounds
and read-only-reader forwarding. Query plans keep indexed point lookups for
manual references and preserve automatic baseline lookup plans. Chromium checks
passed for selection, editable errors, automatic reset, results context and
native no-script submission; selector controls fit nine widths in both themes.
Independent review found no actionable issue. No migrations, dependencies,
commits or releases were introduced at that slice. The completion pass below
subsequently implemented operational reconfiguration and recorded the agent
investigation/fix/verification walkthrough. The real-user study remains open.

### Completion pass (validated 2026-11-27)

- [x] Genuine fresh-context agent investigation of a deliberately broken,
      instrumented fixture: actual MCP evidence, source-linked diagnosis, minimal
      fix and the same workload rerun. Baseline had two traces and one failure;
      candidate had two traces and no observed failure. Comparison coverage stays
      `partial`; absence in this run is not proof of a universal fix. The final
      runtime binary also passed an independent automated replay, recorded
      separately from the genuine agent session in [the evidence](agent-walkthrough.md).
- [x] Published v0.2.0 Windows/amd64 and Linux/amd64 installer/checksum, demo,
      dashboard and MCP setup checks; actual Windows SDK/run and stdio MCP calls.
      Linux Homebrew public-tap install, formula test and release smoke also passed.
      Add executable, manual native/package-manager/hosted Action jobs without
      claiming they ran. See [release evidence](benchmarks/2026-11-27-release-validation.md).
- [x] Immutable operational policies for retention, capacity/full behavior,
      admission, privacy, Budget-history enable/retention and digest scheduling.
      Existing workers read policy at export/write/tick boundaries; accepted
      exports are not canceled. Listener/DB paths/auth/webhook targets remain
      startup settings. Budget tracking must already be enabled for live history.
- [x] Admin preview/apply with exact current retention candidates, explicit
      acknowledgment for destructive/privacy changes, shared revision conflicts,
      environment locks, durable-before-publish YAML and value-free audit.
      Smaller file limits do not compact the file; current strict download
      masking does not rewrite historical records. No background file watcher.
- [x] Full Windows `go test ./...`, `go vet ./...`, pinned staticcheck and
      `go mod tidy -diff`. Linux Docker `-race` passed for config, OTLP receiver,
      SQLite, Budget, notifier, web and CLI packages. Full browser checks passed
      in both themes at nine widths, including live changes and no-JavaScript
      submission. Three release-smoke and nine benchmark-comparison Python tests,
      17 workspace/Action Node tests and workflow actionlint passed.
- [x] Independent code review and focused re-review. Fix current-policy export
      masking, history-change acknowledgment, capacity UI/metrics consistency and
      a stale full-capacity hint after increasing the limit. Regression coverage
      includes persistence failure, null Budget configuration, active requests,
      history and retention behavior. No important review findings remain.

**External evidence still required:** five real developer study sessions,
actual native macOS/ARM64 execution, Scoop installation and hosted release jobs.
Prepared workflows do not count as results. Linux Homebrew passed locally in
Docker; package-manager details and failed setup attempts are recorded in the
release evidence. These gates need the
corresponding people/platforms or a workflow run after publishing the changes.
No participant feedback, hosted run or new release was invented. Existing
uncommitted work was retained; no commit, push or workflow dispatch was performed.

## Current implementation status (2026-11-21)

Reviewed against `55d61fe` plus the current working tree. The three requested
code milestones are implemented:

- [x] Shared group identities and compact member references (schema 17).
      Empty partitions and identities are collected transactionally. Schema 20
      prepares only the affected export and avoids recomputing unchanged extrema.
- [x] Exact hourly group totals, with individual members for at most two edge
      hours. Short windows and search/run/alternate-evidence filters retain
      exact member/legacy paths. There is no sampling or universal constant-time
      claim; high partition diversity can reduce compression.
- [x] Persistent application eviction counters (schemas 18–19), committed with
      deletion and the incoming export. Retention is excluded. A trace counts
      once for each application it touched. The breakdown tracks at most 512
      labels of up to 512 UTF-8 bytes; excess memberships go to a visible overflow
      counter. Earlier global losses are not assigned invented application names.
- [x] Product, security and performance agent source reviews. Resolved findings
      and outstanding validation are tracked below and in the release
      follow-through checklist. These are not human usability sessions or a
      formal security audit.

Next development order from that review:

1. **Completed 2026-11-22:** Always include the selected primary evidence in `investigate_group`, even
   beyond the first 100 spans or after ten earlier errors; disclose partial data.
2. **Completed 2026-11-22:** Distinguish unavailable telemetry/reporting from zero failures in `geko run`
   reports and the GitHub Action, while preserving the child command's exit code.
3. **Release published 2026-11-23:** v0.2.0 is tagged and recorded in the
   changelog. Verification of install-from-archive, `demo`, MCP setup and the
   Action from that exact release remains a separate follow-through task.
4. **Completed 2026-11-23:** MCP setup pins the effective config/database paths;
   `investigate_group` keeps the oldest and newest versions and discloses
   truncation; group notes, states and pins are held to the size limit. Groups
   without stored traces keep their metadata, so a resolved or muted group stays
   so when it recurs; retention expires it as before.
5. Continue measuring write amplification and diverse partitions before
   considering any weaker ingest acknowledgement policy. A full schema 15→20
   upgrade of 400,000 traces was measured on 2026-11-23: 1.43× peak disk,
   atomic rollback when interrupted, and a concurrent reader that blocks only
   WAL truncation ([record](benchmarks/2026-11-23-upgrade-schema15-20.json)).
   A Linux schema 15→21 run passed on 2026-11-24: 32.44 s, 1.53× peak
   main-plus-WAL size, successful atomic rollback/retry and the same reader
   behavior ([record](benchmarks/2026-11-24-linux-upgrade-schema15-21.json)).
   The fixture was reconstructed at the same scale, not byte-identical;
   platform and target-schema differences prevent a speed comparison.

Durable acknowledgement stays the default. Opportunistic group commit already
exists; an optional early-ack policy is a deferred decision, not a release gate.
The CI baseline must come from the actual nightly Linux job, not Windows data.
Hosted CI verification, release-path validation/a public demo, a real agent session recording
and the five-developer study remain delivery or validation work below.

## Phase 1

- [x] Indexed trace summaries and query-plan regression coverage.
- [x] One snapshot for all trace detail sections.
- [x] Loopback Host checks, OTLP partial success and bounded decoding.
- [x] Dependency updates, MIT license and GitHub module path.
- [x] GoReleaser configuration and release workflow.
- [x] Broader safe attribute policy and 32 KiB exception stack traces.
- [x] OTLP/HTTP JSON and direct lookup of healthy trace IDs.
- [x] Node, Python, Java and .NET synthetic JSON export examples.
- [x] CI configuration for staticcheck, govulncheck, race, tidy and fuzz.

The non-Go examples demonstrate the wire protocol, not full application SDK
instrumentation. Arbitrary custom attributes are not retained.

## Phase 2

- [x] Optional OTLP/gRPC listener, including the conventional port 4317.
- [x] Optional separate dashboard/query API listener.
- [x] Error grouping with trace count and first/last receipt timestamps.
- [x] Live updates on Failures using SSE.
- [x] Browse all traces, including successful requests.
- [x] Export and restore redacted OTLP JSON traces.
- [x] Token-protected Docker mode for explicitly configured remote use.
- [x] Indexed ingest-time trace/service projections and cross-export write batching.

Application grouping is separate from error grouping. Trace summaries and
service membership are maintained in SQLite as spans arrive. Application
assignments are resolved on reads, including after historical reassignment.

## Phase 3

- [x] Read-only MCP and `geko failures --json` for coding agents.
- [x] Compare failing and successful traces of the same operation.
- [x] Version-based regression detection.
- [x] VS Code links from recorded stack traces with absolute source paths.
- [x] Evidence-citing error group summaries in the dashboard and group evidence for AI summaries through MCP.

## Phase 4: shared dev and staging instance

One Geko instance on a server receives traces from several applications and
reaches their developers and coding agents. Scope: side projects, dev and
staging. Not production monitoring: no logs or metrics, no threshold alerts,
no multi-user accounts, no built-in ACME, no external databases.

- [x] Tag and verify a first release (`v0.1`).
- [x] Export-only ingest tokens per application (`GEKO_INGEST_TOKENS`).
- [x] Non-loopback listeners require `GEKO_ALLOW_PLAINTEXT=true`.
- [x] `public_url` for the trace endpoint shown behind a proxy.
- [x] Unauthenticated `/healthz` and database-backed `/readyz`.
- [x] `geko backup` with `VACUUM INTO` while the server runs.
- [x] Compose with Caddy (HTTP and gRPC on 443) and a systemd unit in `deploy/`.
- [x] Read-only tokens (`GEKO_READ_TOKENS`) for agents, scripts and viewers.
- [x] Read-only MCP over Streamable HTTP at `/mcp` and `geko failures --server`.
- [x] Webhooks for new and reopened error groups (JSON, Slack, Discord, ntfy).
- [x] Resolve, mute and reopen error groups; "New" marks groups first received
      since the browser's last visit to the open list.
- [x] A connect page that generates exporter environment variables.

## Phase 5: from failure to verified fix

- [x] `geko run -- <command>` configures OTLP for a child command and lists
      its failures. Phase 7 added filtering by run ID.
- [x] MCP `compare_trace` and `compare_versions`; `set_group_state` on `/mcp`
      for full-access clients when `GEKO_MCP_TRIAGE` is set.
- [x] Resolve in a version: only traces from the fixed `service.version` reopen
      the group, so rollouts don't.
- [x] Configurable ingest concurrency, rate-limited logging of rejected
      credentials, and `/metrics`.
- [x] `on_full: evict_fair` evicts from the application holding the most spans.
- [x] Browser sign-in with in-memory sessions and sign-out; no Basic dialog.
- [x] Token reload without restart through `GEKO_TOKENS_FILE`.
- [x] Go benchmarks for ingest, failures and error groups
      (`go test -run '^$' -bench . ./internal/storage/sqlite`).
- [ ] Five-developer usability study. The [study setup](competitive-research.md#facilitated-study)
      and results sheet are ready for participant sessions.
- [x] Repeatable resource comparison with Jaeger's in-memory setup.
- [x] Browser layout checks and screenshot artifacts for both themes in CI.

## Phase 6: trustworthy for a team

- [x] Tag and verify `v0.1.0`, with a multi-arch image at
      `ghcr.io/yunusemrealps/geko`. See [Releasing](releasing.md).
- [x] Triage tokens and `viewer`, `triager` and `admin` roles, in the dashboard,
      the API and `/mcp`.
- [x] Users from an authenticating proxy (oauth2-proxy or Caddy `forward_auth`)
      with per-user roles, trusted only from configured addresses.
- [x] Who resolved or muted a group is stored and shown.
- [x] JSON audit log of sign-ins and changes (`GEKO_AUDIT_LOG`).
- [x] E-mail, card number (Luhn), IBAN (mod-97) and TCKN masking before storage.
- [x] `strict` redaction by default once an access token is configured.

## Phase 7: people who don't write the code

- [x] A note and an issue link per error group, shown in the list and returned by
      `/mcp`.
- [x] **Copy as bug evidence**: Markdown for an issue tracker, from a trace or a
      group.
- [x] **Open in Tempo**: a configurable link from a trace to another trace tool.
- [x] Allowlisted attributes, such as a tenant or order number, stored as HMAC
      hashes and searchable by their value.
- [x] Ingest tokens bound to one application (`GEKO_INGEST_APPLICATIONS`).
- [x] A webhook per application (`GEKO_APPLICATION_WEBHOOKS`).
- [x] `geko run --server` and matching traces to a test run ID.
- [x] Pinned traces that outlive retention and capacity eviction.

## Collector diagnostics and telemetry volume

- [x] [Collector Doctor](collector-doctor.md) checks pipeline wiring and
      diagnoses failures and queue pressure from internal metrics.
- [x] [Telemetry Budget](telemetry-budget.md) reports hourly span volume,
      per-service budget overages, and high-cardinality attributes.

## Phase 8: the first minute

Phases 1 to 7 serve someone who already decided to run Geko. This phase serves
someone who has not: they should see failure evidence before instrumenting an
application, and find a binary without a Go toolchain.

- [x] `geko demo` seeds six hours of a seven-service failing dataset into a
      temporary database, keeps adding live traces, serves it, and opens the
      dashboard. No clone, no exporter variables, no configuration file.
- [x] `geko serve --open` opens the dashboard once the listeners are ready.
- [x] A walkthrough from Error groups to the evidence span and Version
      regressions, recorded from the demo dataset by
      [`scripts/record-walkthrough.mjs`](../scripts/record-walkthrough.mjs) so
      it can be re-recorded for each release, in the README's quick start.
- [x] `--read-only` refuses ingest, triage and import. `geko demo` on an
      address other than loopback serves the demo dataset read-only to anyone,
      at 10 requests a second per client, and
      [`deploy/demo`](../deploy/demo/compose.yaml) runs it behind Caddy.
- [x] Install without Git: install scripts that check `checksums.txt`, a Scoop
      bucket, a Homebrew formula, and release notes that name the archive for
      each platform.
- [x] A green build on master: the browser job builds with `-buildvcs=false`
      inside the Playwright image, and no test binary is tracked.
- [x] Release v0.2.0 includes `geko demo`.
- [x] Verify published v0.2.0 Windows/amd64 and Linux/amd64 installer paths,
      checksums and demo startup ([record](benchmarks/2026-11-27-release-validation.md)).
- [ ] Deferred until hosting is available: a public demo instance at a stable
      address linked from the README. Local read-only demo/deployment assets
      exist; no hosted instance is claimed.

## Phase 9: evidence behind the numbers

Every performance and usability claim in [competitive research](competitive-research.md)
should come from a measurement someone else can repeat. The measured weaknesses
are addressed here, starting with the ones a shared instance hits first.

- [ ] Run the [five-developer study](competitive-research.md#facilitated-study)
      and publish time to evidence, navigation actions and wrong conclusions
      per tool.
- [ ] Deferred: evaluate an optional early-ack policy only after optimizing
      write amplification and proving a practical need. Group commit already
      exists; exports currently wait for commit. An earlier acknowledgement
      changes the durability guarantee and is not required for the next release.
- [x] Wait up to two seconds for an ingest slot instead of refusing at once.
      Eight exporters lost half their exports to HTTP 503 at the default four
      slots and sixteen lost 397 of 512; the same sweep now accepts every
      export at every level, at the same throughput.
- [x] Stop the Failures page reading every stored span to list its
      application filter, which cost 248 ms at 17,408 failing traces and
      varied by a factor of six between rounds. It walks the namespace index
      one application at a time and takes 2.5 ms, and filtering by an
      application no span resolves to answers in 0.08 ms instead of 341 ms
      over 100,000 traces.
- [x] Bound the Overview aggregation. It counted every failing trace in the
      window and read a span for each one, at 941 ms over 200,000 failing
      traces. The count stays exact and index-only; the breakdown covers the
      10,000 most recent traces and the page says so when it sampled. The same
      benchmark takes 84 ms.
- [x] Speed up the paths older than these measurements, measured as a paired
      run against the commit before them: version comparison reads the newest
      10,000 traces of each version (854 ms to 126 ms over 100,000 traces),
      trace comparison looks the operation up when no recent success matches
      (451 ms to 6.8 ms), an export at the size limit evicts once (57 ms to
      9.9 ms, and 161 ms to 12.7 ms with `evict_fair`), webhook checks group
      only new failures (200 ms to 2.6 ms), and read connections map the file
      (error grouping 87 ms to 39 ms).
- [x] Project compact primary-evidence facts for error grouping (schema 16),
      preserving exact counts and resolving application mappings at query time.
      Keep evidence-search and oversized-metadata fallbacks exact.
- [x] Aggregate complete hours from exact per-partition totals. Only up to two
      edge hours need member reads; narrow windows use the member time index.
      Search/run/alternate-evidence fallbacks remain exact. Diverse versions and
      topologies can increase partition count; see the profile measurements.
      This bounds history scanning, not every possible query's wall-clock time.
- [x] A nightly run of [`scripts/bench-native.py`](../scripts/bench-native.py)
      and [`scripts/bench-ingest-concurrency.py`](../scripts/bench-ingest-concurrency.py)
      in CI that publishes their JSON and fails on a regression beyond a
      configured factor, or any export refused with HTTP 503.
- [x] Record the first real Linux nightly result as
      `docs/benchmarks/ci-baseline.json`, with artifact checksum provenance.
      The workflow now requires this file and tests its regression/refusal
      guards; Windows measurements are not used as the CI baseline.
- [x] A soak run of one million spans at a 64 MiB limit, with a restart
      halfway. Schema 16 was retested: the file held at the limit, no export
      was refused, sampled memory peaked at 36.26 MiB, and restart took
      0.511 seconds. It retained 47,808 traces at 702 main-file bytes per
      span, versus schema 15's 59,200 traces and 567 bytes per span. Groups
      took 149.9 ms on the smaller final store, versus 891.6 ms before.

## Phase 10: the coding agent as the first reader

Geko already serves `/mcp`, `compare_trace` and `compare_versions`. This phase
treats an agent, not a person, as the first thing that reads a failure, because
that is the workflow Geko aims to make easier. Agent access alone is not a
unique capability; evaluate the end-to-end investigation workflow.

- [x] One command to register Geko with an MCP client: `geko mcp setup
      claude-code|cursor|vscode`, locally over stdio or with `--server` over
      Streamable HTTP, keeping the other servers in the file.
- [x] A GitHub Action that runs a test suite through `geko run`, writes the
      failing traces to the job summary, comments them on the pull request,
      and attaches each as OTLP JSON to restore in any Geko. CI runs it
      against the example on every push.
- [x] One MCP call, `investigate_group`, that returns the group, its latest
      trace with span timings, the evidence spans with exceptions, stack
      traces and code locations, the same operation when it succeeded, and
      the versions its traces came from, oldest first.
- [x] A [recorded genuine agent investigation](agent-walkthrough.md) of a
      deliberately broken fixture: actual trace/MCP evidence, fresh-context
      diagnosis, minimal source fix and unchanged workload verification
      (2026-11-27). This does not replace a human study or a production trial.
- [x] Release v0.2.0 includes the Action and `geko run --report`.
- [ ] Verify `uses: YunusEmreAlps/geko@v0.2.0` with the release installer,
      without the source-built `geko-binary` override.

## Phase 11: a team that keeps using it

Adoption after the first week depends on Geko reaching people without their
opening it. Still not production monitoring: no logs, no metrics, no threshold
alerts.

- [x] A weekly digest per webhook, `GEKO_DIGEST=monday 09:00`: active, new,
      reopened, resolved and the largest groups of each application's week.
- [x] Group ownership: `owners` rules map services and applications to
      teams, and notifications, the digest, the dashboard and the MCP group
      tools name the owner.
- [x] A portable failure bundle: the group, its note and issue link and its
      ten newest traces in one file, downloaded from the group and imported
      into another instance, which copies the note when its group has none.
- [x] Per-application storage in Settings: each application's share of the
      stored spans and of the size limit, and the owner `evict_fair` evicts
      from first.
- [x] Count capacity evictions per application and show retained history,
      persistent losses, coverage gaps and bounded-label overflow on Storage.
      Retention is not counted; cross-application totals need not sum to the
      global trace count.

Not in scope: Geko keeps no user or password database; people sign in with a
token or through your identity provider's proxy.

## OpenTelemetry fidelity completion (validated 2026-11-27)

**Goal:** retain bounded, privacy-filtered trace context from ingest through
SQLite, UI and OTLP export, with honest diagnostics about missing evidence.
Use the existing normalized model and a defaulted JSON metadata column; do not
store raw OTLP or bypass redaction. No logs/metrics backend or custom SDK.

- [x] Preserve validated Span Links, trace state/flags, resource/scope schema URLs
      and producer dropped counters; distinguish old records without coverage.
- [x] Preserve non-exception event attributes and opt-in custom scalar attributes
      with exact per-location allowlists, hard limits and strict-mode protection.
      Keep privacy filtering and truncation counts separate from producer drops.
- [x] Persist/query/show/export/restore metadata without losing integer precision;
      test legacy databases, current strict downloads and linked-trace navigation.
- [x] Make Collector Doctor validation coverage explicit; detect unresolved
      configuration inputs without resolving secrets by default. An explicit
      CLI-only local binary can run distribution-specific validation with a
      five-second timeout and discarded output; the UI never executes it.
- [x] Persist privacy-safe Budget cardinality counts through existing bounded
      checkpoints; report partial/lower-bound aggregation and measurement scope.
- [x] Add reproducible official SDK/protocol/Collector compatibility checks.
      Run available cells and distinguish prepared workflows from observed runs.
- [x] Run focused regressions, full Go/static checks, browser checks and Linux
      race tests; review security, allocation bounds and backwards compatibility.

No commit, push, release or hosted workflow dispatch is part of this work.

Validation (2026-11-27): the full Windows Go suite, vet, pinned
staticcheck, module-tidy diff, actionlint, 12 Python regression tests and
17 Node regression tests passed. Full Chromium checks passed in both themes
at nine widths, including opened link/context/drop/filter disclosures, long
status values and no-script settings. Official Collector validation accepted
a valid config and rejected unsupported exporter options without exposing
process output. The [recorded SDK matrix](benchmarks/2026-11-27-otel-compatibility.json)
passed all 30 selected cells / 60 traces against the final binary, including
Go link/event and numeric-type preservation through OTLP downloads. Linux
Docker `-race` passed for config, privacy, OTLP, SQLite, Budget, Collector Doctor,
web and CLI; the final shared-envelope accounting optimization also passed a
fresh OTLP race run. Resource/Scope filtering and schema checks run once per
envelope, then copy immutable counts to each span. Independent review findings
on double-type fidelity, transfer provenance, location-specific limits and
historical allocation bounds were fixed and re-reviewed without serious
remaining issues. No commit or workflow dispatch was performed.

Trace-only scope remains intentional: Budget bytes describe accepted Span
protobuf size, not wire traffic or billing. Historical cardinality is a bounded
privacy-safe lower bound, not an exact cross-session union. Extra attributes
are explicitly opted-in scalars; strict mode still takes precedence. The SDK
record names unexercised cells; prepared hosted CI is not a completed run.

## Validation follow-through (validated locally 2026-11-27)

Use the existing official SDK fixture and manual release workflow; do not add
application features without demonstrated need or claim external jobs ran.

- [x] Add official Go OTLP/gRPC exporter support to the finite fixture and
      compatibility matrix. First observe the current fixture refusing gRPC,
      then verify both Go protocols through direct, Collector HTTP and Collector
      gRPC paths, preserving links, event numeric types and privacy boundaries.
- [x] Add a separate published `YunusEmreAlps/geko@v0.2.0` Action job to the manual
      release workflow. Keep checkout-Action testing as a separate check; verify
      no source-built binary override, comments disabled and positive actual SDK
      failure evidence. Do not dispatch the workflow or mark its hosted result done.
- [x] Update protocol counts and evidence; run full Go/static/script checks and
      workflow validation. Native/macOS/Scoop/ARM64 and real-user sessions stay open.

No commits, staging, push, deployment or hosted workflow dispatch.

Local verification: all 33 selected SDK cells / 66 traces passed; all six Go
HTTP/gRPC route cells preserved links, retry integers above 2^53 and doubles in
stored API/OTLP downloads. The [new evidence](benchmarks/2026-11-27-otel-compatibility-grpc.json)
records matching binary and Collector checksums. Full Go tests and actionlint
passed, along with vet, pinned staticcheck and a clean module-tidy diff.
Focused independent review found no actionable issue. The published-tag Action
job is prepared, not run; existing external evidence checkboxes remain open.

## Ingest concurrency investigation (validated 2026-11-27)

- [x] Control the experiment before tuning: equal total exports and warm-up per
      level, isolated fresh databases, rotating level order and repeated rounds.
      Preserve the legacy mode for historical results; report request latency,
      client CPU and per-round spread without hiding any refused exports.
- [x] Reproduce 1/4/16-exporter behavior on the current binary, then profile the
      single writer separately with the same fixed total workload. Measurements
      run exclusively, not concurrently with profiling/tests.
- [x] Change production batching/admission only when measurements show a real
      bottleneck; preserve durable commit acknowledgment and failure isolation.
- [x] Record actual results and uncertainty; test the harness/summary and any
      demonstrated optimization. No baseline replacement, commit or push.

Result: deterministic tests reproduced admission barging. FIFO slot reservations
fixed it with cancellation, expiry and live-limit coverage. In four local paired
16-exporter samples, receiver-busy refusals fell from 52 to zero and median
accepted-request p95 fell from 1,458.77 to 938.10 ms. Local throughput ranges
overlap; four-exporter results show no established speedup. SQLite mutex waiting
was negligible, while SQL execution and durable commits dominated profiling.
No write-slot, durability or batch-policy change was made. Statement reuse is
a future A/B candidate, not an implemented optimization or promised gain.

See [the investigation](benchmarks/2026-11-27-ingest-concurrency.md) and its raw
JSON for workload, binary hashes, mixed ordering, accepted-only percentiles and
host caveats. Full Windows Go/static/module checks, 18 Python benchmark tests,
actionlint, independent review and Linux OTLP race (including 100 stress repeats)
passed. CI now measures 512 attempted exports per level in three rotated rounds;
its existing native baseline was retained. No hosted run, commit or push.

## Export tail-latency investigation (accepted 2026-11-28)

- [x] Split sequential write timing into begin/capacity, insert and commit with
      32 warmups/512 exports; compare default vs disabled auto-checkpoint only in
      disposable diagnostics. Observe WAL size without triggering checkpoints.
- [x] Test narrowly bounded reuse of the full 128-span INSERT via a DB-prepared
      statement acquired before BeginTx, retaining the single writer and durable
      commit acknowledgment. Partial chunks retain the original query path.
      Retry failed/canceled preparation; preserve duplicate/cancel/capacity behavior.
- [x] Run same-host isolated A/B measurements and source reviews. Adopt only if
      supported by data; keep WAL/synchronous defaults unchanged. Record variance
      and separate local results from the hosted Linux p95 observation.
- [x] Run relevant/full correctness, static and race checks and update evidence.
      No baseline replacement, commit, push or hosted workflow dispatch.

Windows result: no production optimization adopted. Disabling auto-checkpoint
reduced commit p95 but not total p95 consistently and grew WAL to 190.88 MiB.
Three alternating native pairs did not support retaining the prepared INSERT:
across-round export p95 medians were 55.23 ms original / 60.64 ms candidate,
with direction varying by pair. Candidate source and raw observations are
preserved in [the report](benchmarks/2026-11-28-export-tail.md); the production
writer is unchanged. Full Windows Go/static checks passed. The Linux follow-up
below completed the remaining comparison and race coverage; the hosted Linux
regression's cause is still not established.

Linux follow-up: four alternating pairs showed original/candidate p95 medians
of 60.06/53.69 ms, while parallel throughput medians were 5,427/5,246 spans/s
with direction changing between pairs. The disposable benchmark builds shared
an omitted `.mjs` asset; the HTTP/API-only observations are diagnostic evidence,
not release-package/browser validation. Linux stage checks reproduced lower
commit p95 with checkpoints disabled but WAL growth to 190.88 MiB. No writer or
checkpoint change met the cross-platform acceptance criteria.

The full Linux race attempt passed every package except web, which detected
the missing asset in the disposable copy. After restoring complete tracked
assets, CLI and web race reruns passed. This is combined package coverage, not
a claim that one full-suite command passed cleanly. Exact commands, the initial
failure, corrected rerun and environment limitations are in the report and
its Linux JSON. Existing CI baseline/thresholds and production behavior remain
unchanged. No hosted workflow, commit or push was performed.

### Stability-first acceptance boundary

Keep the existing writer as the accepted implementation for this iteration.
There is no absolute millisecond target: Windows and hosted Linux measurements
are not interchangeable, and the present samples do not establish a repeatable
production regression. Further optimization requires all of these conditions:

- Preserve FULL synchronous commits, automatic WAL checkpoints, bounded
  admission and commit-before-acknowledgment. Do not trade persistence or raise
  concurrency merely to improve benchmark numbers.
- Compare the same workload on the same host with fresh databases and alternating
  original/candidate order. Use at least three pairs and an order-reversal check;
  report every round and spread. This is an experimental minimum, not a claim
  of statistical significance. Inconsistent results mean keep the original.
- Demonstrate a repeatable improvement in the targeted latency without a
  repeatable throughput regression, new refusals, incorrect row counts or
  unbounded memory/WAL growth. Preserve cancellation, duplicate handling,
  rollback, capacity eviction/rejection and shared-write failure isolation.
- Pass relevant regression tests, full Go/static checks and the Linux race gate
  before adopting a writer change. Retain the existing CI baseline and its
  regression threshold; do not relax either to accommodate a candidate.

This iteration is closed with measurements and diagnostics, without a production
writer change. Linux comparison and race coverage are recorded above, including
the packaging limitation and corrected rerun. There is no remaining implementation
item in this iteration. A future optimization needs a new measured hypothesis;
this does not authorize an open-ended tuning loop.
