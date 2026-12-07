package web

import (
	"strings"
	"testing"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

func TestTimingCategoryUsesExplicitClientMarkers(t *testing.T) {
	for _, tc := range []struct {
		name         string
		kind         telemetry.SpanKind
		attributes   telemetry.Attributes
		want, reason string
	}{
		{"database", telemetry.KindClient, telemetry.Attributes{"db.system.name": "private-system"}, "Database client", "db.system.name"},
		{"legacy database", telemetry.KindClient, telemetry.Attributes{"db.system": "private-system"}, "Database client", "db.system"},
		{"rpc", telemetry.KindClient, telemetry.Attributes{"rpc.system.name": "private-system"}, "RPC client", "rpc.system.name"},
		{"legacy rpc", telemetry.KindClient, telemetry.Attributes{"rpc.system": "private-system"}, "RPC client", "rpc.system"},
		{"http", telemetry.KindClient, telemetry.Attributes{"http.request.method": "GET"}, "HTTP client", "http.request.method"},
		{"legacy http", telemetry.KindClient, telemetry.Attributes{"http.method": "GET"}, "HTTP client", "http.method"},
		{"missing strict markers", telemetry.KindClient, nil, "Client", "protocol unavailable"},
		{"malformed markers", telemetry.KindClient, telemetry.Attributes{"db.system": 12, "rpc.system": "  "}, "Client", "protocol unavailable"},
		{"mixed markers", telemetry.KindClient, telemetry.Attributes{"db.system": "private-system", "http.method": "POST"}, "Client", "multiple protocol markers"},
		{"internal marker is not a client", telemetry.KindInternal, telemetry.Attributes{"db.system": "private-system"}, "Internal span", "span kind"},
		{"producer", telemetry.KindProducer, nil, "Producer span", "span kind"},
		{"consumer", telemetry.KindConsumer, nil, "Consumer span", "span kind"},
		{"server", telemetry.KindServer, nil, "Server span", "span kind"},
		{"unknown", telemetry.KindUnspecified, nil, "Recorded span", "kind unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			span := investigation.Span{Kind: tc.kind, Attributes: tc.attributes, SpanSummary: investigation.SpanSummary{Operation: "SQL SELECT HTTP RPC database"}}
			label, reason := timingCategory(span)
			if label != tc.want || !strings.Contains(reason, tc.reason) {
				t.Fatalf("category = %q (%q), want %q (%q)", label, reason, tc.want, tc.reason)
			}
			if strings.Contains(reason, "private-system") {
				t.Fatal("raw protocol value leaked into the display")
			}
		})
	}
}
