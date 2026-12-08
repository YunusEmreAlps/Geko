---
slug: /
---

# Geko documentation

Published site: [geko-docs.netlify.app](https://geko-docs.netlify.app/).
The [agents guide](https://geko-docs.netlify.app/agents/) covers coding-agent setup
and test-run workflows. This directory is the site's Markdown source.

Start with the [quick start](getting-started.md), then choose a guide for
the task at hand. Examples and screenshots use synthetic data unless a dated
validation record says otherwise.

## Use Geko

| Task | Guide |
| --- | --- |
| Send your first trace or diagnose a missing trace | [Connect your application](connect.md) |
| Find exceptions, inspect spans and compare requests | [Investigate a failure](investigate.md) |
| Separate projects, namespaces and environments | [Group multiple applications](investigate.md#group-multiple-applications) |
| Configure ports, retention, capacity or privacy | [Configuration and reference](configuration.md) |
| Use Docker, remote access, tokens or a reverse proxy | [Run Geko for a team](server.md) |
| Give a coding agent read access or inspect a test run | [Coding agents and test runs](agents.md) |
| Share captured evidence or compare it offline | [Offline evidence packages](evidence.md) |
| Inspect Collector pipelines and internal metrics | [Collector Doctor](collector-doctor.md) |
| Review volume, service budgets and attribute cardinality | [Telemetry Budget](telemetry-budget.md) |

## Examples

- [Go checkout](https://github.com/YunusEmreAlps/geko/blob/master/examples/go/README.md): instrumented HTTP success, failure and retry scenarios.
- [Official SDK examples](https://github.com/YunusEmreAlps/geko/blob/master/examples/sdk/README.md): Node.js, Python, Java and .NET, with explicit exporter shutdown.
- [Service map](https://github.com/YunusEmreAlps/geko/blob/master/examples/service-map/README.md): a synthetic trace across five services.
- [OTLP/HTTP JSON](https://github.com/YunusEmreAlps/geko/blob/master/examples/otlp-json/README.md): send a synthetic trace using standard libraries.
- [Agent walkthrough](agent-walkthrough.md): a deliberate Go defect, recorded MCP evidence, source repair and repeated-run comparison.

## Source builds and releases

These guides describe the current checkout. A feature present in source is not
necessarily in an installed release. [CHANGELOG.md](https://github.com/YunusEmreAlps/geko/blob/master/CHANGELOG.md) separates
**Unreleased** changes from tagged versions; run `geko version` to identify your
binary. A release archive does not require Go to run.

For source-only features, use the Go version in [go.mod](https://github.com/YunusEmreAlps/geko/blob/master/go.mod), build from
the repository root, and invoke that binary explicitly:

```sh
go build -o bin/geko ./cmd/geko
./bin/geko version
```

On Windows use `go build -o bin/geko.exe ./cmd/geko` and `./bin/geko.exe`.
Run comparisons, offline evidence commands and the source-only workflows marked
in their guides are not part of the documented v0.2.0 baseline. Avoid mixing a
new source guide with an older binary or Action tag. Dashboard assets are
embedded, so restart/rebuild after changing them.

## Maintain and validate

| Topic | Reference |
| --- | --- |
| Internal data flow, storage and privacy | [Architecture](https://github.com/YunusEmreAlps/geko/blob/master/docs/architecture.md) |
| Supported protocols, SDKs and capture limits | [OpenTelemetry compatibility](otel-compatibility.md) |
| Publish packages or understand snapshot validation | [Releasing](https://github.com/YunusEmreAlps/geko/blob/master/docs/releasing.md) |
| Completed work, next phases and external dependencies | [Roadmap](https://github.com/YunusEmreAlps/geko/blob/master/docs/roadmap.md) |
| Comparison methodology and benchmark interpretation | [Competitive research](https://github.com/YunusEmreAlps/geko/blob/master/docs/competitive-research.md) |
| Recorded platform coverage | [Published-release validation](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-release-validation.md) |

Files under `benchmarks/` are dated measurements and validation records, not
current installation instructions or performance guarantees. Local source,
local archived-binary, hosted CI and published-release checks are distinct.
Agent reviews and synthetic fixtures do not replace real-project or participant
observations. Preserve these distinctions when quoting results.
