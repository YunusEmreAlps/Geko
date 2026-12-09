package otlp

import (
	"bytes"
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/privacy"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestDependencyCaptureProtocolsAndTransferRespectPolicy(t *testing.T) {
	id := telemetry.TraceID{1}
	policy := privacy.AttributeRetention{Span: []string{"messaging.system.name", "messaging.operation.type", "messaging.destination.name", "server.address", "server.port"}}
	source := investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: "0200000000000000", Service: "api", Operation: "send"}, Kind: telemetry.KindProducer, Start: time.Unix(1, 0), End: time.Unix(1, 1),
		ResourceAttributes: telemetry.Attributes{"service.name": "api"}, Attributes: telemetry.Attributes{"messaging.system.name": "kafka", "messaging.operation.type": "send", "messaging.destination.name": "orders", "server.address": "broker.local", "server.port": int64(9092)},
		OTel: telemetry.Metadata{Present: true, Links: []telemetry.Link{{TraceID: hex.EncodeToString(id[:]), SpanID: "0300000000000000"}}}}
	body, err := EncodeTraceJSON(id, false, func(visit func(investigation.Span) error) error { return visit(source) }, policy)
	if err != nil {
		t.Fatal(err)
	}
	var request collector.ExportTraceServiceRequest
	if err := decodeJSON(body, &request); err != nil {
		t.Fatal(err)
	}
	wire, err := proto.Marshal(&request)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"opt-in", "default", "strict", "protected"} {
		for _, protocol := range []string{"json", "protobuf", "grpc", "restore"} {
			t.Run(mode+"/"+protocol, func(t *testing.T) {
				var captured []telemetry.Span
				receiver := NewHandlerWithRedaction(writeFunc(func(_ context.Context, _ time.Time, spans []telemetry.Span) error { captured = spans; return nil }), mode == "strict")
				if mode != "default" {
					receiver.WithAttributeRetention(policy)
				}
				if mode == "protected" {
					search, err := privacy.NewAttributeSearch("messaging.destination.name", strings.Repeat("ab", 32))
					if err != nil {
						t.Fatal(err)
					}
					receiver.WithAttributeSearch(search)
				}
				switch protocol {
				case "json", "protobuf":
					payload, content := body, jsonContentType
					if protocol == "protobuf" {
						payload, content = wire, protobufContentType
					}
					r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/v1/traces", bytes.NewReader(payload))
					r.Header.Set("Content-Type", content)
					w := httptest.NewRecorder()
					receiver.ServeHTTP(w, r)
					if w.Code != 200 {
						t.Fatalf("ingest: %d %s", w.Code, w.Body)
					}
				case "grpc":
					client := collector.NewTraceServiceClient(grpcClient(t, receiver, "127.0.0.1:4317"))
					if _, err := client.Export(t.Context(), &request); err != nil {
						t.Fatal(err)
					}
				case "restore":
					_, err := receiver.RestoreTraceJSON(t.Context(), bytes.NewReader(body), func(context.Context, telemetry.TraceID) (bool, error) { return false, nil })
					if err != nil {
						t.Fatal(err)
					}
				}
				if len(captured) != 1 || len(captured[0].OTel.Links) != 1 {
					t.Fatalf("capture: %+v", captured)
				}
				attrs := captured[0].Attributes
				if mode == "strict" || mode == "default" {
					if attrs["messaging.system.name"] != nil || attrs["server.address"] != nil || attrs["messaging.destination.name"] != nil {
						t.Fatal("retention policy bypassed", attrs)
					}
				} else if attrs["messaging.system.name"] != "kafka" || attrs["server.port"] != int64(9092) {
					t.Fatal("opt-in capture lost", attrs)
				}
				if mode == "protected" && (attrs["messaging.destination.name"] != nil || attrs[privacy.AttributeDigestPrefix+"messaging.destination.name"] == nil) {
					t.Fatal("protected destination disclosed", attrs)
				}
			})
		}
	}
}
