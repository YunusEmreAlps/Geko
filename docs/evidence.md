# Offline evidence packages

Share captured run evidence without a running Geko instance. [Documentation index](README.md).

**Unreleased source feature:** build from this checkout; these commands are not
in v0.2.0. After `geko run --report after -- <your test command>` finishes:

```sh
geko evidence preview --from after --json
geko evidence pack --from after --out investigation-package
geko evidence inspect --from investigation-package --json
```

Without `--json`, the summary shows capture/package timestamps in UTC, explicit
integrity/privacy results, listed failures, exported trace files, truncation,
comparison presence and payload bytes. A missing count is printed as `unknown`,
not zero. The preview package timestamp is proposed; preview writes nothing.
Preview and pack do not claim integrity verification of the completed package:
run inspect for that check. `Comparison: included` means the captured file is
present, not that its observations prove a fix. JSON fields and package contents
are unchanged.

The output directory must be new and its parent must already exist. Preview
validates and lists the proposed files without writing them. Pack leaves the
source unchanged, creates files with mode 0600 (subject to platform permissions)
and publishes `manifest.json` last. An interrupted write can leave an incomplete directory;
choose a new output path on retry. Do not pack while the producer is updating
its report: files are read sequentially, not as an atomic database snapshot.

Packages contain canonical `run.json`, `report.json`, a generated `README.md`,
up to 25 single-trace OTLP JSON files and, when present, a comparison recomputed
from its two snapshots. Other source files, including arbitrary Markdown,
configuration and credentials, are ignored. Trace files must match their IDs;
known report counts must match the files. Unavailable counts stay unknown even
when some trace files were collected. Test assertion results are not included.

Trace redaction defaults to `strict`, removing exception messages/stacks in
favor of the existing type/hash representation. `--redaction best_effort` is an
explicit alternative for preview/pack. Both reapply the default retained-field
policy, so custom retained fields can be omitted. Snapshot labels and other
metadata remain as captured and can still contain sensitive data. Review the
files before sharing; neither mode promises a secret-free package.

The `geko.evidence/v1` manifest records capture context, partial-data status,
redaction policy and each file's size/SHA-256. Inspect checks the captured bytes,
paths, IDs and metadata without loading Geko config, contacting a server,
restoring data or executing content. `integrity_verified: true` confirms this
check; `privacy_verified` remains false. Hashes do not authenticate the author.
Coverage is retained-only and run membership is declared by the source report;
missing failures do not prove a fix. Restore individual `traces/*.json` files
through **Traces > All traces > Restore a trace** if needed; original run
membership is not automatically restored.

Inputs are bounded: 4 MiB and 2,048 spans per trace, 2 MiB for the run snapshot,
64 KiB for report metadata, 5 MiB for a comparison, 128 KiB for the manifest,
and 64 MiB total package payload. Pack buffers the bounded output; inspect
retains the checksum-verified input for semantic validation. These are file
limits, not a promise about process memory. Symlinks, nonregular files,
unexpected package files and unsafe paths are rejected.

Try the [packaged synthetic walkthrough](agent-walkthrough.md#include-a-portable-evidence-package)
for a reproducible failing-run, source-repair and comparison example.

## Compare packages

To compare portable evidence after the live data is gone, pass package directories
instead of individual files:

```sh
geko compare-runs --baseline before-package --candidate after-package --json
```

Each directory must be a complete `geko.evidence/v1` package. Every declared
file is checked for integrity, size, path and semantic consistency before the
captured `run.json` is used. A changed trace or README fails the operation even
if the snapshot itself is intact; plain report directories are not packages.
The snapshot comes from the same verified bytes, without reopening the file.
Packages are verified sequentially. Either side may instead be an existing
run ID or standalone snapshot file; files alone do not provide package-level
integrity checks. Prefix a directory whose name is itself a valid run ID with
`./` to select the path rather than the ID.

Two packages require no config, database, server or restoration. Results retain
the existing comparison JSON shape and capture-time `partial`/`unavailable`
semantics. A package's saved comparison is validated but is not substituted for
the requested comparison of these two snapshots. This does not authenticate
an author, verify privacy, establish matching test selection or restore run
membership. Trace citations can be unavailable in the current dashboard.

## GitHub Action handoff

The source Action can opt into the same strict preview/pack/inspect workflow
with `package-evidence: "true"`. Only a verified package is eligible for upload;
unavailable packaging has no raw-report fallback and does not replace the test
command's exit code. The default remains the existing raw-report artifact.
Both the Action and binary must support the feature; it is not in v0.2.0.
See [Action configuration and output guarantees](agents.md#optional-verified-package-source-builds).
Package integrity does not verify privacy; this option does not redact the
existing job summary, PR comment or command logs.

## What is not included

Packages do not contain test assertion results, command logs, source code or MCP
transcripts. Run membership is report-declared. The existing dashboard can restore
individual trace files, but automatic whole-package import is not implemented.
A captured comparison can remain useful after retention removes its live links;
missing evidence and `not_observed` are not proof of a fix.
