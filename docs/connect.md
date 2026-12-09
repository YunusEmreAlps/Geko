# Connect your application

Exporter settings, ports and receiver limits. [Documentation index](README.md).

Point your OpenTelemetry trace exporter at Geko. Your application keeps its
own port; Geko listens on 4318.

For runnable applications using official SDKs, see [Go checkout](https://github.com/YunusEmreAlps/geko/blob/master/examples/go/README.md)
and [Node.js, Python, Java and .NET examples](https://github.com/YunusEmreAlps/geko/blob/master/examples/sdk/README.md). They
record real HTTP requests and flush exports before exit. On **Connect**, start
a 60-second check before running an example, then use **Check again** to see
newly accepted telemetry. A printed trace ID alone does not prove delivery.

## Send traces to the default HTTP receiver

Set these values before starting your instrumented application. The dashboard
and HTTP receiver share `http://127.0.0.1:4318` by default.

```sh
# bash / zsh
export OTEL_SERVICE_NAME=orders-api
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=http/protobuf
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:4318/v1/traces
```

```powershell
# PowerShell
$env:OTEL_SERVICE_NAME = 'orders-api'
$env:OTEL_EXPORTER_OTLP_TRACES_PROTOCOL = 'http/protobuf'
$env:OTEL_EXPORTER_OTLP_TRACES_ENDPOINT = 'http://127.0.0.1:4318/v1/traces'
```

Send a request to your application, then open **Settings → Receiver**. It shows
the effective trace endpoint, the last accepted export, and rejection counts by
reason.

> **Important:**
> The HTTP receiver accepts OTLP protobuf (`http/protobuf`) or JSON
> (`http/json`), uncompressed or gzip. OTLP/gRPC is available when `grpc_addr`
> is configured. Some SDKs default to gRPC on port 4317, so match the SDK protocol
> and endpoint to an enabled receiver.

| Limit | Value | What happens |
| --- | --- | --- |
| Request body | 4 MiB, before and after gzip | HTTP 413 |
| Spans per request | 2,048 | HTTP 413. SDK defaults (512) fit; lower a Collector's batch size if needed. |
| Invalid spans in a batch | Dropped individually | Valid spans are stored. The response reports `partial_success` and Settings counts them. |
| Concurrent exports | 4 by default; configurable | HTTP 503 with `Retry-After` |

If another process such as a local OpenTelemetry Collector already uses port
4318, set a different [`listen_addr`](configuration.md) and copy the new trace
endpoint from **Settings → Receiver**.

## Use separate ports or gRPC

OTLP/gRPC and a separate dashboard port are optional. For example, add these
settings to `geko.yaml` and restart Geko:

```yaml
listen_addr: "127.0.0.1:14318"
grpc_addr: "127.0.0.1:14317"
dashboard_addr: "127.0.0.1:8081"
```

Open the dashboard at `http://127.0.0.1:8081`. Send HTTP traces to
`http://127.0.0.1:14318/v1/traces`, or configure your SDK for gRPC:

```sh
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=grpc
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:14317
```

These are SDK environment settings; use your shell's environment-variable
syntax. For PowerShell, use `$env:NAME = 'value'`. A gRPC endpoint has no
`/v1/traces` suffix. Use `127.0.0.1:4317` for
the conventional gRPC port when available. The alternative ports above avoid
conflicting with a local Collector. If `dashboard_addr` is set, only that
listener serves the dashboard and query API; HTTP ingest remains on
`listen_addr`. Listeners default to loopback. `geko doctor` checks every
configured port. Both transports share redaction, capacity policy, admission
limits, and the receiver counters shown in Settings.

## If the trace does not appear

| Symptom | Check |
| --- | --- |
| A trace ID is printed, but Geko has no trace | A generated ID is not an export receipt. Read SDK export errors, wait for the batch delay, and flush/shut down short-lived exporters. |
| `HTTP response to HTTPS client` | Geko's default local receiver uses `http://`, not `https://`. Set an explicit endpoint URL before starting the app. |
| Exporter tries port 4317 | Configure HTTP/protobuf on 4318, or explicitly enable `grpc_addr` and use gRPC. |
| Address already in use | Your app keeps its own port. Change Geko's listener if a Collector already occupies 4318, then update the exporter endpoint. |
| Requests work but no exports arrive | Confirm an SDK/agent is installed and instrumentation is enabled. Environment variables configure an exporter; they do not create instrumentation. |
| Exports are rejected | Check the HTTP/gRPC response, token, namespace restrictions and receiver limits. Use Settings counters and Geko logs for the relevant layer. |
| Export succeeded, but the trace is absent from a list | Check application/service/time filters. Use **Traces → All traces → Go to trace ID** for successful traces too; retention or eviction can remove older data. |

## Follow delivery evidence

In source builds after v0.2.0, **Connect → Delivery diagnostics** brings four
existing sources together. The disclosure opens when a 60-second check starts;
exporter setup remains available even if one diagnostic source cannot be read.

| Stage | Evidence and scope | Next step |
| --- | --- | --- |
| Service observation | A recent committed export matching the selected service and namespace in the check window; not proof of credential or transport. | Generate a request, check again, then open the observed or retained service traces. A missing sample does not prove missing instrumentation. |
| Receiver | Accepted exports, partial rejections and rejection reasons across all applications, cumulative since this receiver started. | Compare exporter response codes with endpoint/protocol, batch limits, namespace/Host restrictions and admission/storage settings. Authentication failures happen before receiver counters; inspect Geko logs. |
| Storage | A bounded metadata read: main/WAL/reusable bytes, capacity policy, pinned traces and persistent eviction/rejection counts. These counters cover the database lifetime. | Review storage and retention; use the existing `geko doctor` for integrity and port checks. A file at its limit may still accept writes into reusable pages, and counters cannot identify a specific missing trace. |
| Collector | Whether sources are configured, and the time, coverage and severity counts of the last explicitly requested Collector Doctor report in this server session. | Open **Inspect Collector** for full evidence and recommendations; **Back to connection check** preserves the selected service/application/protocol/token name and observation start. |

Opening or refreshing Connect never scrapes a Collector or starts a polling
worker. Requesting **Collector Doctor**, its Refresh or sample comparison runs
that existing inspection and updates the shared summary. A summary older than
five minutes is labelled stale; every summary is historical evidence, not proof
of the Collector's current health or this service's delivery. Restarting Geko
clears it. An SDK exporting directly to Geko does not need a Collector check.
The shared summary contains no raw findings, configuration paths, metrics URLs
or credentials. Collector checks and return navigation retain the existing
dashboard access rules and work without JavaScript.

Storage diagnostics share dashboard query admission and have a 500 ms deadline.
Busy, failed or cancelled reads show **Unavailable** rather than blocking setup
behind a full database scan or suggesting that the database was integrity-checked.
Listener availability, SDK TLS configuration and external network delivery are
not probed by this page. Existing `geko doctor` and `geko doctor --collector`
commands retain their behavior.

## Captured OpenTelemetry context

Source builds after v0.2.0 preserve bounded Span Links, flags, filtered trace
state, resource/scope schema URLs and producer-reported dropped counts. The
trace inspector separates **SDK-reported drops** from **Geko filtering**. These
are observations of this received span, not an end-to-end completeness claim.
Filtered-attribute counts describe omitted pairs; retained text can also contain
redaction replacements. No count certifies that all sensitive text was detected.
SDK counters do not count whole traces removed by upstream sampling.

Existing database records are retained; their new metadata field defaults to
unknown, not zero drops. Invalid/zero link IDs and links beyond 128 per span are
omitted and counted without discarding an otherwise valid span. Links open the
referenced trace/span; its target may be absent because of sampling, separate
exports or retention. Events retain their own producer attribute-drop count.

Non-exception events retain the scalar fields `retry.attempt`, `retry.count`,
`retry.delay_ms`, `error.type`, `event.name`, `event.domain` and
`messaging.operation.type`. Add other exact keys explicitly in YAML:

```yaml
attribute_retention:
  resource: [project.revision]
  scope: [library.mode]
  span: [order.id, custom.enabled]
  event: [retry.reason]
  link: [link.kind]
```

Lists accept at most 32 exact keys per location and require restart. Wildcards,
reserved `geko.*` keys and known credential/payload keys are refused. Opt-in
values pass the same best-effort text redaction; arbitrary sensitive data may
still have no recognizable pattern. Supported values are strings, signed
integers, booleans and finite doubles. Arrays/maps/bytes are omitted and counted,
not silently stringified. Extra strings are bounded to 1,024 UTF-8 bytes; built-in
fields retain their existing limits. Exact integer values survive storage and
OTLP export without conversion through float64.

Strict redaction ignores these extra-key lists and drops trace state. Protected
attribute-search keys remain HMAC-only, even when also opted into retention.
Schema URLs must be bounded HTTP(S) URLs without credentials, query or fragment;
invalid or privacy-filtered metadata is omitted and counted.

Trace and bundle downloads reapply the current privacy policy and configured
extra-key lists. Standard OTLP fields preserve allowed producer context. A small,
versioned set of reserved `geko.otel.*` scalar attributes carries Geko filtering
counts and legacy capture status across Geko export/restore. These are untrusted
transfer diagnostics, never invented producer dropped counts or an authenticity
claim. Other backends may ignore them. Restoring a file applies the receiving
instance's own policy and adds any new filtering to the reported counts.

See [SDK/Collector compatibility checks](otel-compatibility.md) for the tested
protocol matrix and how to reproduce it.

## Capture dependency labels

The source-build dependency map reuses retained span attributes. Best-effort
capture already includes selected `db.*`/`rpc.*` fields and HTTP methods; it does
not retain messaging system/destination or server addresses by default. To opt
in, merge these exact keys into your existing YAML and restart Geko:

```yaml
attribute_retention:
  span:
    - messaging.system.name
    - messaging.system
    - messaging.operation.type
    - messaging.destination.template
    - messaging.destination.name
    - server.address
    - server.port
```

Use the modern or legacy system key actually emitted by your instrumentation.
The graph recognizes compatible create/send/receive/process/settle activities;
a PRODUCER or CONSUMER kind alone cannot identify Kafka. A retained destination
template is preferred over the destination name. Destination/address labels may
identify customers or internal infrastructure: opt in only to fields you need.
Existing best-effort redaction and size limits still apply. Strict mode ignores
extra retention keys; protected attribute search remains HMAC-only. Previously
filtered values cannot be reconstructed. Message IDs, payloads and SQL text are
not needed by the map. See [dependency operations](investigate.md#inspect-dependency-operations).

## Ingest saturation and concurrency

When all configured slots are active, HTTP/gRPC exports wait in FIFO order for
up to the existing two-second admission budget. A released slot is reserved for
the oldest valid queued export before it is woken. Cancellation/timeout returns
reserved capacity. Restores use the same gate without waiting and cannot skip
queued exports. Existing accepted work drains when the live limit decreases.

More SDK exporters can increase queue latency once the single writer saturates;
increasing `ingest_concurrency` does not add SQLite writers. Use fixed-work,
repeated comparisons and inspect refused exports rather than judging capacity
from one sweep value. See [the measured investigation](https://github.com/YunusEmreAlps/geko/blob/master/docs/benchmarks/2026-11-27-ingest-concurrency.md)
for the workload, source profiles and uncertainty.
