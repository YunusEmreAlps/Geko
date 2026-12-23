# Synthetic service map demo

This example exports a single **synthetic** trace with five services. It does
not run five network services or measure real network latency. Service names
start with `demo-`, and timing is explicit fixture data for inspecting the UI.

Start Geko, then run from the repository root in PowerShell:

```powershell
$env:OTEL_EXPORTER_OTLP_TRACES_ENDPOINT = 'http://127.0.0.1:4318/v1/traces'
go run ./examples/service-map
```

Open Failures and select `POST /checkout` from `demo-frontend`. Its service map
shows frontend → checkout → catalog, inventory and payments. Select payments
to inspect the recorded timeout. Expand **Span waterfall** to inspect timings.
The printed trace ID can also be pasted into **Go to trace ID**.

From v0.3.0, Geko also shows synthetic PostgreSQL/Redis operations and unknown or
conflicting client markers. For Kafka send/process observations and their
explicit Span Link correlation, merge the following into Geko's config and
restart Geko before running the example:

```yaml
attribute_retention:
  span: [messaging.system.name, messaging.operation.type, messaging.destination.name]
```

The sample does not connect to PostgreSQL, Redis or Kafka and does not validate
a real messaging SDK integration. Same-topic labels do not establish delivery;
the sample supplies its Span Link explicitly. No extra fields are retained by
default, and strict mode ignores the extra-key list.

The graph shows this trace's recorded parent-child relations, dependency
observations and explicit Span Link correlation, not an aggregate infrastructure
map. Dependency nodes are operations, not unique servers. Nodes count spans, not requests. Error counts
mean spans with failure evidence, not a service health assessment. Same-service
relationships stay within a node. Missing parents do not create guessed links.
Maps read at most 500 spans and explicitly mark truncated results. Concurrent
late arrivals may become visible on the next page refresh.
