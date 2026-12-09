package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

func TestServiceMapObservedRelationships(t *testing.T) {
	spans := []investigation.Span{
		{SpanSummary: investigation.SpanSummary{SpanID: "1", Service: "frontend"}},
		{SpanSummary: investigation.SpanSummary{SpanID: "2", Service: "frontend"}, ParentID: "1"},
		{SpanSummary: investigation.SpanSummary{SpanID: "3", Service: "payments"}, ParentID: "2", StatusCode: telemetry.StatusError},
		{SpanSummary: investigation.SpanSummary{SpanID: "4", Service: "payments"}, ParentID: "2"},
		{SpanSummary: investigation.SpanSummary{SpanID: "5", Service: "orphan"}, ParentID: "missing"},
	}
	view := serviceMap(spans, &spans[2], "/traces/demo", false)
	if len(view.Nodes) != 3 || len(view.Edges) != 1 || view.MissingParents != 1 {
		t.Fatalf("incorrect topology: %+v", view)
	}
	if !strings.Contains(view.Edges[0].Label, "2 observed parent-child links") {
		t.Fatal(view.Edges)
	}
	for _, node := range view.Nodes {
		if node.Name == "payments" && (node.Count != 2 || node.Errors != 1 || !node.Selected || !strings.Contains(node.URL, "span=3")) {
			t.Fatalf("incorrect evidence target: %+v", node)
		}
	}
}

func TestServiceMapDependencyPrivacyAndAccessibleEvidence(t *testing.T) {
	s := investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: "0100000000000000", Service: "<script>alert(1)</script>"}, Kind: telemetry.KindClient, Attributes: telemetry.Attributes{"db.system": "postgresql", "server.address": "<script>alert(1)</script>"}}
	view := dependencyServiceMap("01000000000000000000000000000000", []investigation.Span{s}, &s, "/traces/demo", false, true)
	tmpl, err := template.ParseFS(files, "templates/service_map.html")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := tmpl.ExecuteTemplate(&b, "service-map", view); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1 dependency observations", "PostgreSQL", "Relationships and evidence", "Inspect span 0100000000000000", "map-operation", "not unique servers or broker health"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(b.String(), "<script>") {
		t.Fatal("unescaped graph content")
	}
	if !strings.Contains(b.String(), "&lt;script&gt;") {
		t.Fatal("fixture did not exercise captured-label escaping")
	}
	s.Attributes["server.address"] = "old-private-target.local"
	strict := dependencyServiceMap("01000000000000000000000000000000", []investigation.Span{s}, &s, "/traces/demo", false, false)
	b.Reset()
	if err := tmpl.ExecuteTemplate(&b, "service-map", strict); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "old-private-target") {
		t.Fatal("strict graph revealed historical target")
	}
}

func TestServiceMapWorstCaseRenderIsBounded(t *testing.T) {
	spans := make([]investigation.Span, 500)
	for i := range spans {
		spans[i] = investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: fmt.Sprintf("%016x", i+1), Service: fmt.Sprintf("service-%03d", i)}, Kind: telemetry.KindServer}
	}
	for i := range spans {
		for j := 0; j < 128; j++ {
			spans[i].OTel.Links = append(spans[i].OTel.Links, telemetry.Link{TraceID: strings.Repeat("1", 32), SpanID: spans[(i+j+1)%len(spans)].SpanID})
		}
	}
	view := dependencyServiceMap(strings.Repeat("1", 32), spans, nil, "/traces/demo", false, false)
	tmpl, err := template.ParseFS(files, "templates/service_map.html")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := tmpl.ExecuteTemplate(&b, "service-map", view); err != nil {
		t.Fatal(err)
	}
	if len(view.Edges) > 256 || b.Len() > 2<<20 || !strings.Contains(b.String(), "Span Link candidates omitted") {
		t.Fatalf("unbounded rendering: %d edges, %d bytes", len(view.Edges), b.Len())
	}
}

func TestServiceMapLongReturnDoesNotAmplifyEvidenceHTML(t *testing.T) {
	const id = "11111111111111111111111111111111"
	var spans []investigation.Span
	for i := 0; i < 128; i++ {
		spans = append(spans, investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: fmt.Sprintf("%016x", i+100), Service: fmt.Sprintf("target-%d", i)}, Kind: telemetry.KindServer})
	}
	for i := 0; i < 16; i++ {
		s := investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: fmt.Sprintf("%016x", i+1), Service: fmt.Sprintf("source-%d", i/8)}, Kind: telemetry.KindServer}
		for j := 0; j < 128; j++ {
			s.OTel.Links = append(s.OTel.Links, telemetry.Link{TraceID: id, SpanID: spans[j].SpanID})
		}
		spans = append(spans, s)
	}
	view := traceView{ServiceMap: dependencyServiceMap(id, spans, nil, "/traces/"+id, false, false)}
	view.preserveReturn("/traces?service=" + strings.Repeat("a", 7500))
	view.preserveReading()
	if !view.ServiceMap.ContextLimited || !strings.Contains(view.BackURL, strings.Repeat("a", 7500)) {
		t.Fatal("long return context was not explicitly limited/preserved")
	}
	tmpl, err := template.ParseFS(files, "templates/service_map.html")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := tmpl.ExecuteTemplate(&b, "service-map", view.ServiceMap); err != nil {
		t.Fatal(err)
	}
	if b.Len() > 2<<20 {
		t.Fatalf("return-context amplification: %d bytes", b.Len())
	}
}

func BenchmarkServiceMapRender(b *testing.B) {
	spans := make([]investigation.Span, 500)
	for i := range spans {
		spans[i] = investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: fmt.Sprintf("%016x", i+1), Service: fmt.Sprintf("service-%02d", i%12)}, Kind: telemetry.KindServer}
		if i > 0 {
			spans[i].ParentID = spans[i-1].SpanID
		}
	}
	tmpl, err := template.ParseFS(files, "templates/service_map.html")
	if err != nil {
		b.Fatal(err)
	}
	var sample bytes.Buffer
	if err := tmpl.ExecuteTemplate(&sample, "service-map", serviceMap(spans, nil, "/traces/demo", false)); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		view := serviceMap(spans, nil, "/traces/demo", false)
		if err := tmpl.ExecuteTemplate(io.Discard, "service-map", view); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(sample.Len()), "html-bytes")
}

func TestServiceMapCyclesAndLongNames(t *testing.T) {
	spans := []investigation.Span{
		{SpanSummary: investigation.SpanSummary{SpanID: "1", Service: strings.Repeat("長", 40)}, ParentID: "3"},
		{SpanSummary: investigation.SpanSummary{SpanID: "2", Service: "b"}, ParentID: "1"},
		{SpanSummary: investigation.SpanSummary{SpanID: "3", Service: "c"}, ParentID: "2"},
	}
	a := serviceMap(spans, nil, "/traces/demo", false)
	b := serviceMap([]investigation.Span{spans[2], spans[0], spans[1]}, nil, "/traces/demo", false)
	if len(a.Nodes) != 3 || len(a.Edges) != 3 || !reflect.DeepEqual(a, b) {
		t.Fatalf("layout must be deterministic and retain cycles: %+v / %+v", a, b)
	}
	for _, n := range a.Nodes {
		if len([]rune(n.Label)) > 24 {
			t.Fatal("unbounded label")
		}
	}
}

func TestServiceMapSeparatesEnvironmentsAndAggregatesInstances(t *testing.T) {
	spans := []investigation.Span{
		{SpanSummary: investigation.SpanSummary{SpanID: "1", Service: "api", Application: "Storefront"},
			ResourceAttributes: telemetry.Attributes{"deployment.environment.name": "prod", "service.instance.id": "pod-a"}},
		{SpanSummary: investigation.SpanSummary{SpanID: "2", Service: "api", Application: "Storefront"},
			ResourceAttributes: telemetry.Attributes{"deployment.environment": "prod", "service.instance.id": "pod-b"}},
		{SpanSummary: investigation.SpanSummary{SpanID: "3", Service: "api", Application: "Storefront"},
			ResourceAttributes: telemetry.Attributes{"deployment.environment.name": "staging", "service.instance.id": "pod-c"}},
	}
	separate := serviceMap(spans, &spans[0], "/traces/demo", false)
	if len(separate.Nodes) != 2 || !reflect.DeepEqual(separate.SelectedInstances, []string{"pod-a", "pod-b"}) {
		t.Fatalf("separate environments: %+v", separate)
	}
	merged := serviceMap(spans, &spans[0], "/traces/demo", true)
	if len(merged.Nodes) != 1 || !reflect.DeepEqual(merged.SelectedInstances, []string{"pod-a", "pod-b", "pod-c"}) ||
		!strings.Contains(merged.Nodes[0].URL, "environments=merged") {
		t.Fatalf("merged environments: %+v", merged)
	}
}
