# Get started

Geko receives OpenTelemetry traces, stores them in SQLite and helps you start an
investigation from failure evidence. It runs as a single binary. This site
documents the current development checkout; use `geko version` to identify your
binary and check local availability notes before trying newer commands.

## Install a release

Download an archive for your operating system and architecture from
[GitHub Releases](https://github.com/YunusEmreAlps/geko/releases). Verify it
against that release's `checksums.txt`, extract it and run the binary. Go is not
required for release archives. Alternatively, use the checksum-verifying scripts:

```sh
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/YunusEmreAlps/geko/master/scripts/install.sh | sh
```

```powershell
# Windows PowerShell
irm https://raw.githubusercontent.com/YunusEmreAlps/geko/master/scripts/install.ps1 | iex
```

The scripts accept `GEKO_VERSION` to pin a release. See the
[repository installation table](https://github.com/YunusEmreAlps/geko#install)
for Scoop, Homebrew and Go installation. For Docker, follow the
[token-protected setup](server.md#docker-with-a-token).

## Explore the demo

```sh
geko version
geko demo
```

The demo opens a temporary synthetic dataset in your browser. Open
**Traces → Error groups**, choose a group and follow its evidence span.
Stopping the demo removes its temporary database. Use normal server mode for
your own traces:

```sh
geko serve --open
```

The default dashboard and HTTP receiver share
[http://127.0.0.1:4318](http://127.0.0.1:4318). Your application keeps its own
port, such as 8080. Configure an instrumented application's exporter with an
explicit HTTP endpoint, then generate a request:

```sh
export OTEL_SERVICE_NAME=orders-api
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=http/protobuf
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:4318/v1/traces
```

These variables configure an existing SDK; they do not instrument an application.
For PowerShell, gRPC, delivery checks and missing trace IDs, follow
[Connect your application](connect.md). Flush short-lived exporters before exit.

## Investigate a request

1. Open **Failures** for exception, HTTP 5xx or span-error evidence.
2. Open a trace and select its evidence span; follow the service map and waterfall.
3. For a successful trace, use **Traces → All traces → Go to trace ID**.

Read [the investigation guide](investigate.md) for grouping, comparison and
triage. A successful response can contain a child exception; observed failure
evidence and the request outcome are shown separately.

## Build the development checkout

Use the Go version in
[go.mod](https://github.com/YunusEmreAlps/geko/blob/master/go.mod):

```sh
git clone https://github.com/YunusEmreAlps/geko.git
cd geko
go run ./cmd/geko demo
```

For subsequent commands, use `go run ./cmd/geko` instead of `geko` from the repo
root, or build `go build -o bin/geko ./cmd/geko` and invoke `./bin/geko`.
On Windows build `go build -o bin/geko.exe ./cmd/geko` and invoke `./bin/geko.exe`.
Dashboard assets are embedded: rebuild/restart
after editing them. New source features may differ from the
[v0.2.0 documentation baseline](https://github.com/YunusEmreAlps/geko/tree/v0.2.0/docs).
