package web

import (
	"strings"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

// timingCategory displays only fixed labels/key names, never attribute values.
// Operation names and HTTP status codes cannot establish a client protocol.
func timingCategory(span investigation.Span) (string, string) {
	if span.Kind != telemetry.KindClient {
		switch span.Kind {
		case telemetry.KindInternal:
			return "Internal span", "span kind"
		case telemetry.KindServer:
			return "Server span", "span kind"
		case telemetry.KindProducer:
			return "Producer span", "span kind; no synchronous-call inference"
		case telemetry.KindConsumer:
			return "Consumer span", "span kind; no synchronous-call inference"
		default:
			return "Recorded span", "kind unavailable"
		}
	}
	label, reason, matches := "Client", "protocol unavailable", 0
	for _, protocol := range []struct {
		label string
		keys  []string
	}{
		{"Database client", []string{"db.system.name", "db.system"}},
		{"RPC client", []string{"rpc.system.name", "rpc.system"}},
		{"HTTP client", []string{"http.request.method", "http.method"}},
	} {
		for _, key := range protocol.keys {
			value, ok := span.Attributes[key].(string)
			if ok && strings.TrimSpace(value) != "" {
				matches++
				label, reason = protocol.label, "retained "+key+" attribute"
				break
			}
		}
	}
	if matches > 1 {
		return "Client", "multiple protocol markers; not resolved"
	}
	return label, reason
}
