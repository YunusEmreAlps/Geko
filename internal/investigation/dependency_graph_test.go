package investigation

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

const graphTrace = "01000000000000000000000000000000"

func graphSpan(id, service string, kind telemetry.SpanKind, attrs telemetry.Attributes) Span {
	return Span{SpanSummary: SpanSummary{SpanID: id, Service: service}, Kind: kind, Attributes: attrs}
}

func TestDependencyGraphClassifiesObservedOperations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  telemetry.SpanKind
		attrs telemetry.Attributes
		want  DependencyKind
	}{
		{"database", telemetry.KindClient, telemetry.Attributes{"db.system.name": "postgresql"}, DependencyDatabase},
		{"legacy database", telemetry.KindClient, telemetry.Attributes{"db.system": "mysql"}, DependencyDatabase},
		{"redis", telemetry.KindClient, telemetry.Attributes{"db.system": "redis"}, DependencyCache},
		{"rpc", telemetry.KindClient, telemetry.Attributes{"rpc.system": "grpc"}, DependencyRPC},
		{"http", telemetry.KindClient, telemetry.Attributes{"http.request.method": "GET"}, DependencyHTTP},
		{"unknown", telemetry.KindClient, nil, DependencyClient},
		{"malformed", telemetry.KindClient, telemetry.Attributes{"db.system": 17}, DependencyClient},
		{"unknown system", telemetry.KindClient, telemetry.Attributes{"db.system": "unrecognized"}, DependencyClient},
		{"alias conflict", telemetry.KindClient, telemetry.Attributes{"db.system": "mysql", "db.system.name": "postgresql"}, DependencyClient},
		{"family conflict", telemetry.KindClient, telemetry.Attributes{"db.system": "redis", "http.method": "GET"}, DependencyClient},
		{"no name inference", telemetry.KindClient, telemetry.Attributes{"custom.protocol": "kafka"}, DependencyClient},
		{"internal", telemetry.KindInternal, telemetry.Attributes{"db.system": "redis"}, DependencyService},
		{"server", telemetry.KindServer, telemetry.Attributes{"http.method": "GET"}, DependencyService},
	} {
		t.Run(tc.name, func(t *testing.T) {
			span := graphSpan("1", "api", tc.kind, tc.attrs)
			span.Operation = "SELECT Redis Kafka HTTP"
			g := BuildDependencyGraph(graphTrace, []Span{span}, DependencyGraphOptions{})
			if tc.want == DependencyService {
				if len(g.Nodes) != 1 || len(g.Relations) != 0 {
					t.Fatalf("unexpected inference: %+v", g)
				}
				return
			}
			if len(g.Nodes) != 2 || len(g.Relations) != 1 || g.Nodes[1].Kind != tc.want || g.Nodes[1].Source.SpanID != "1" {
				t.Fatalf("classification = %+v, want %s", g, tc.want)
			}
		})
	}
}

func TestDependencyGraphKeepsServiceIdentityAndEvidence(t *testing.T) {
	a := graphSpan("1", "api", telemetry.KindServer, nil)
	a.Application = "shop"
	a.ResourceAttributes = telemetry.Attributes{"service.namespace": "checkout", "deployment.environment.name": "prod", "service.instance.id": "pod-a"}
	b := a
	b.SpanID = "2"
	b.ResourceAttributes = telemetry.Attributes{"service.namespace": "checkout", "deployment.environment": "prod", "service.instance.id": "pod-b"}
	c := a
	c.SpanID = "3"
	c.ResourceAttributes = telemetry.Attributes{"service.namespace": "checkout", "deployment.environment.name": "staging"}
	d := graphSpan("4", "worker", telemetry.KindServer, nil)
	d.ParentID = "1"
	d.StatusCode = telemetry.StatusError
	e := graphSpan("5", "worker", telemetry.KindServer, nil)
	e.ParentID = "missing"
	g := BuildDependencyGraph(graphTrace, []Span{a, b, c, d, e}, DependencyGraphOptions{SelectedSpanID: "2"})
	if g.Services != 3 || g.MissingParents != 1 || len(g.Relations) != 1 {
		t.Fatalf("graph: %+v", g)
	}
	for _, n := range g.Nodes {
		if n.Selected && (n.Count != 2 || !reflect.DeepEqual(n.Instances, []string{"pod-a", "pod-b"})) {
			t.Fatal(n)
		}
	}
	merged := BuildDependencyGraph(graphTrace, []Span{a, b, c, d, e}, DependencyGraphOptions{MergeEnvironments: true})
	if merged.Services != 2 {
		t.Fatal(merged)
	}
	// Reordering inputs must not change layout or evidence choice.
	reordered := BuildDependencyGraph(graphTrace, []Span{e, d, c, b, a}, DependencyGraphOptions{SelectedSpanID: "2"})
	if !reflect.DeepEqual(g, reordered) {
		t.Fatal("graph depends on input order")
	}
}

func TestDependencyGraphLabelsNeverDefineIdentity(t *testing.T) {
	a := graphSpan("1", "api", telemetry.KindClient, telemetry.Attributes{"db.system": "postgresql", "server.address": "db.local", "server.port": int64(5432)})
	b := a
	b.SpanID = "2"
	g := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{AllowCapturedTargetLabels: true})
	if len(g.Nodes) != 3 || g.Nodes[1].ID == g.Nodes[2].ID || g.Nodes[1].Target != "db.local:5432" {
		t.Fatal(g)
	}
	a.Attributes = telemetry.Attributes{"db.system": "postgresql", "server.address": "other.local", "server.port": int64(5432)}
	changed := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{AllowCapturedTargetLabels: true})
	if g.Nodes[1].ID != changed.Nodes[1].ID {
		t.Fatal("label changed identity")
	}
	strict := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{})
	for _, n := range strict.Nodes {
		if n.Target != "" {
			t.Fatal("strict showed old target", n)
		}
	}
	a.Attributes = telemetry.Attributes{"db.system": "postgresql", "server.address": "db.local", "server.port": json.Number("5432")}
	stored := BuildDependencyGraph(graphTrace, []Span{a}, DependencyGraphOptions{AllowCapturedTargetLabels: true})
	if stored.Nodes[1].Target != "db.local:5432" {
		t.Fatal("stored numeric port not recognized", stored.Nodes[1])
	}
	for _, attrs := range []telemetry.Attributes{
		{"db.system": "postgresql", "server.address": "[redacted]"},
		{"db.system": "postgresql", "server.address": "db.local", "server.port": true},
		{"db.system": "postgresql", "server.address": "https://user:password@host"},
		{"db.system": "postgresql", "server.address": "host\nprivate"},
	} {
		a.Attributes = attrs
		n := BuildDependencyGraph(graphTrace, []Span{a}, DependencyGraphOptions{AllowCapturedTargetLabels: true}).Nodes[1]
		if n.Target != "" {
			t.Fatalf("invalid endpoint displayed: %+v", n)
		}
	}
}

func TestDependencyGraphDeduplicatesOnlyObservedClientServer(t *testing.T) {
	client := graphSpan("1", "api", telemetry.KindClient, telemetry.Attributes{"http.method": "GET"})
	server := graphSpan("2", "remote", telemetry.KindServer, nil)
	server.ParentID = "1"
	before := BuildDependencyGraph(graphTrace, []Span{client}, DependencyGraphOptions{})
	after := BuildDependencyGraph(graphTrace, []Span{client, server}, DependencyGraphOptions{})
	if before.Observations != 1 || after.Observations != 0 || len(after.Relations) != 1 {
		t.Fatal(before, after)
	}
	if after.Relations[0].Evidence[0].SpanID != "1" {
		t.Fatal("client evidence missing", after)
	}
	server.Kind = telemetry.KindInternal
	if BuildDependencyGraph(graphTrace, []Span{client, server}, DependencyGraphOptions{}).Observations != 1 {
		t.Fatal("inferred a server from another kind")
	}
}

func TestDependencyGraphObservationBudgetAndPartialInput(t *testing.T) {
	spans := make([]Span, 130)
	for i := range spans {
		spans[i] = graphSpan(fmt.Sprintf("%016x", i+1), "api", telemetry.KindClient, nil)
	}
	selected := spans[129].SpanID
	g := BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{SelectedSpanID: selected})
	if g.Observations != 128 || g.OmittedObservations != 2 {
		t.Fatal(g)
	}
	found := false
	for _, n := range g.Nodes {
		if n.Kind != DependencyService && n.Selected {
			found = true
		}
	}
	if !found {
		t.Fatal("selected evidence lost to budget")
	}
	slices.Reverse(spans)
	if !reflect.DeepEqual(g, BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{SelectedSpanID: selected})) {
		t.Fatal("budget selection is unstable")
	}
	large := make([]Span, MapSpanLimit+1)
	for i := range large {
		large[i] = graphSpan(fmt.Sprintf("%016x", i+1), "api", telemetry.KindClient, nil)
	}
	partial := BuildDependencyGraph(graphTrace, large, DependencyGraphOptions{SelectedSpanID: large[500].SpanID})
	if !partial.Truncated || partial.Spans != 500 {
		t.Fatal(partial)
	}
	for _, n := range partial.Nodes {
		if n.Selected {
			t.Fatal("selected span outside snapshot was injected")
		}
	}
}

func BenchmarkDependencyGraph(b *testing.B) {
	for _, mode := range []string{"services", "mixed"} {
		b.Run(mode, func(b *testing.B) {
			spans := make([]Span, MapSpanLimit)
			for i := range spans {
				spans[i] = graphSpan(fmt.Sprintf("%016x", i+1), fmt.Sprintf("service-%d", i%12), telemetry.KindServer, nil)
				if i > 0 {
					spans[i].ParentID = spans[i-1].SpanID
				}
				if mode == "mixed" && i%2 == 0 {
					spans[i].Kind = telemetry.KindClient
					spans[i].Attributes = telemetry.Attributes{"db.system": "postgresql", "server.address": strings.Repeat("d", 128)}
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{AllowCapturedTargetLabels: true})
			}
		})
	}
}

func TestDependencyGraphMessagingActivities(t *testing.T) {
	for _, tc := range []struct {
		operation string
		kind      telemetry.SpanKind
		want      bool
	}{
		{"create", telemetry.KindProducer, true}, {"send", telemetry.KindProducer, true}, {"send", telemetry.KindClient, true},
		{"receive", telemetry.KindClient, true}, {"process", telemetry.KindConsumer, true}, {"settle", telemetry.KindClient, true},
		{"send", telemetry.KindConsumer, false}, {"process", telemetry.KindClient, false},
	} {
		s := graphSpan("1", "worker", tc.kind, telemetry.Attributes{"messaging.system.name": "kafka", "messaging.operation.type": tc.operation, "messaging.destination.name": "orders"})
		g := BuildDependencyGraph(graphTrace, []Span{s}, DependencyGraphOptions{AllowCapturedTargetLabels: true})
		if tc.want {
			if g.Observations != 1 || g.Nodes[1].Kind != DependencyMessaging || !strings.Contains(g.Nodes[1].Name, tc.operation) || g.Nodes[1].Target != "orders" {
				t.Fatalf("%s/%d: %+v", tc.operation, tc.kind, g)
			}
		} else {
			for _, n := range g.Nodes {
				if n.Kind == DependencyMessaging {
					t.Fatalf("incompatible kind inferred: %+v", g)
				}
			}
		}
	}
	for _, attrs := range []telemetry.Attributes{
		{"messaging.system": "kafka", "messaging.system.name": "rabbitmq", "messaging.operation.type": "send"},
		{"messaging.system": "kafka", "messaging.operation.type": "send", "db.system": "redis"},
		{"messaging.destination.name": "orders"},
	} {
		g := BuildDependencyGraph(graphTrace, []Span{graphSpan("1", "api", telemetry.KindClient, attrs)}, DependencyGraphOptions{})
		if g.Nodes[1].Kind != DependencyClient {
			t.Fatal(g)
		}
	}
	legacy := graphSpan("1", "api", telemetry.KindProducer, telemetry.Attributes{"messaging.system": "kafka", "messaging.operation.type": "send"})
	if BuildDependencyGraph(graphTrace, []Span{legacy}, DependencyGraphOptions{}).Observations != 1 {
		t.Fatal("legacy marker lost")
	}
	legacy.Attributes = nil
	if BuildDependencyGraph(graphTrace, []Span{legacy}, DependencyGraphOptions{}).Observations != 0 {
		t.Fatal("producer kind alone inferred Kafka")
	}
}

func TestDependencyGraphLinksRequireExactSnapshotIdentity(t *testing.T) {
	a := graphSpan("0000000000000001", "api", telemetry.KindServer, nil)
	b := graphSpan("0000000000000002", "worker", telemetry.KindServer, nil)
	b.OTel.Links = []telemetry.Link{{TraceID: graphTrace, SpanID: a.SpanID}, {TraceID: graphTrace, SpanID: a.SpanID}, {TraceID: strings.Repeat("2", 32), SpanID: a.SpanID}, {TraceID: graphTrace, SpanID: b.SpanID}, {TraceID: graphTrace, SpanID: "0000000000000099"}}
	g := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{})
	if len(g.Relations) != 1 || g.Relations[0].Kind != RelationLink || g.Relations[0].Count != 1 || g.UnavailableLinkCandidates != 2 || g.InternalLinkCandidates != 1 {
		t.Fatal(g)
	}
	b.ParentID = a.SpanID
	combined := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{})
	if len(combined.Relations) != 1 || combined.Relations[0].Kind != RelationParent || combined.Relations[0].Count != 1 || combined.Relations[0].LinkCount != 1 {
		t.Fatal("parent/link double counted", combined)
	}
	b.ParentID = ""
	b.Service = "api"
	internal := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{})
	if len(internal.Relations) != 0 || internal.InternalLinkCandidates != 2 {
		t.Fatal("service self-loop", internal)
	}
}

func TestDependencyGraphLinkAndEvidenceBudgets(t *testing.T) {
	spans := make([]Span, MapSpanLimit)
	for i := range spans {
		spans[i] = graphSpan(fmt.Sprintf("%016x", i+1), fmt.Sprintf("service-%03d", i), telemetry.KindServer, nil)
	}
	for i := range spans {
		for j := 0; j < 128; j++ {
			spans[i].OTel.Links = append(spans[i].OTel.Links, telemetry.Link{TraceID: graphTrace, SpanID: spans[(i+j+1)%len(spans)].SpanID})
		}
	}
	g := BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{})
	if len(g.Relations) != 256 || g.OmittedLinkCandidates == 0 || len(g.Relations) > 1000 {
		t.Fatalf("unbounded graph: %d, %d", len(g.Relations), g.OmittedLinkCandidates)
	}
	slices.Reverse(spans)
	if !reflect.DeepEqual(g, BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{})) {
		t.Fatal("link selection unstable")
	}
	for i := range spans {
		spans[i].Service = "one"
		spans[i].ParentID = ""
		spans[i].OTel.Links = nil
	}
	spans[0].Service = "root"
	for i := 1; i < len(spans); i++ {
		spans[i].ParentID = spans[0].SpanID
	}
	evidence := BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{})
	if len(evidence.Relations) != 1 || len(evidence.Relations[0].Evidence) != 8 || evidence.Relations[0].OmittedEvidence != 491 {
		t.Fatal("evidence cap", evidence.Relations)
	}
}

func BenchmarkDependencyGraphLinks(b *testing.B) {
	spans := make([]Span, MapSpanLimit)
	for i := range spans {
		spans[i] = graphSpan(fmt.Sprintf("%016x", i+1), fmt.Sprintf("service-%03d", i), telemetry.KindServer, nil)
	}
	for i := range spans {
		for j := 0; j < 128; j++ {
			spans[i].OTel.Links = append(spans[i].OTel.Links, telemetry.Link{TraceID: graphTrace, SpanID: spans[(i+j+1)%len(spans)].SpanID})
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{})
	}
}

func TestDependencyGraphLinkAllocationsStayBounded(t *testing.T) {
	spans := make([]Span, MapSpanLimit)
	for i := range spans {
		spans[i] = graphSpan(fmt.Sprintf("%016x", i+1), fmt.Sprintf("service-%03d", i), telemetry.KindServer, nil)
	}
	for i := range spans {
		for j := 0; j < 128; j++ {
			spans[i].OTel.Links = append(spans[i].OTel.Links, telemetry.Link{TraceID: graphTrace, SpanID: spans[(i+j+1)%len(spans)].SpanID})
		}
	}
	allocs := testing.AllocsPerRun(1, func() { BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{}) })
	if allocs >= 10000 {
		t.Fatalf("per-link allocation amplification: %.0f allocations", allocs)
	}
}

func TestDependencyGraphParentLinkOverlapUsesExactSpanPair(t *testing.T) {
	a := graphSpan("0000000000000001", "producer", telemetry.KindProducer, telemetry.Attributes{"messaging.system": "kafka", "messaging.operation.type": "send"})
	b := graphSpan("0000000000000002", "consumer", telemetry.KindConsumer, telemetry.Attributes{"messaging.system": "kafka", "messaging.operation.type": "process"})
	b.ParentID = a.SpanID
	b.OTel.Links = []telemetry.Link{{TraceID: graphTrace, SpanID: a.SpanID}}
	g := BuildDependencyGraph(graphTrace, []Span{a, b}, DependencyGraphOptions{})
	parents, correlations := 0, 0
	for _, r := range g.Relations {
		if r.Kind == RelationParent {
			parents++
			if r.LinkCount != 1 {
				t.Fatal("exact span link lost", r)
			}
		}
		if r.Kind == RelationLink {
			correlations++
		}
	}
	if parents != 1 || correlations != 0 {
		t.Fatalf("duplicate relationship: %+v", g.Relations)
	}
	a.Kind = telemetry.KindServer
	a.Attributes = nil
	b.Kind = telemetry.KindServer
	b.Attributes = nil
	b.OTel.Links = nil
	c := a
	c.SpanID = "0000000000000003"
	d := b
	d.SpanID = "0000000000000004"
	d.ParentID = ""
	d.OTel.Links = []telemetry.Link{{TraceID: graphTrace, SpanID: c.SpanID}}
	g = BuildDependencyGraph(graphTrace, []Span{a, b, c, d}, DependencyGraphOptions{})
	if len(g.Relations) != 2 {
		t.Fatal("unrelated link folded into parent relation", g.Relations)
	}
	for _, r := range g.Relations {
		if r.Kind == RelationParent && r.LinkCount != 0 {
			t.Fatal("unrelated link qualified parent", r)
		}
	}
}

func TestDependencyGraphOmittedEvidenceCountsSourceOnce(t *testing.T) {
	spans := []Span{graphSpan("0000000000000064", "target", telemetry.KindServer, nil), graphSpan("0000000000000065", "target", telemetry.KindServer, nil)}
	for i := 0; i < 9; i++ {
		s := graphSpan(fmt.Sprintf("%016x", i+1), "source", telemetry.KindServer, nil)
		s.OTel.Links = []telemetry.Link{{TraceID: graphTrace, SpanID: spans[0].SpanID}, {TraceID: graphTrace, SpanID: spans[1].SpanID}}
		spans = append(spans, s)
	}
	g := BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{})
	if len(g.Relations) != 1 || g.Relations[0].Count != 18 || g.OmittedEvidence != 1 {
		t.Fatal(g.Relations, g.OmittedEvidence)
	}
}

func TestDependencyGraphPrioritizesEffectiveClientEvidence(t *testing.T) {
	var spans []Span
	for i := 0; i < 9; i++ {
		c := graphSpan(fmt.Sprintf("%016x", i+1), "client", telemetry.KindClient, nil)
		s := graphSpan(fmt.Sprintf("%016x", i+101), "server", telemetry.KindServer, nil)
		s.ParentID = c.SpanID
		spans = append(spans, c, s)
	}
	for _, selected := range []bool{true, false} {
		options := DependencyGraphOptions{}
		if selected {
			options.SelectedSpanID = spans[16].SpanID
		} else {
			spans[16].StatusCode = telemetry.StatusError
		}
		g := BuildDependencyGraph(graphTrace, spans, options)
		if len(g.Relations) != 1 || len(g.Relations[0].Evidence) != 8 || g.Relations[0].Evidence[0].SpanID != spans[16].SpanID {
			t.Fatal("selected/error client not prioritized", g.Relations)
		}
	}
}

func TestDependencyGraphDoesNotMutateSnapshot(t *testing.T) {
	a := graphSpan("0000000000000002", "api", telemetry.KindClient, telemetry.Attributes{"db.system": "redis"})
	a.OTel.Links = []telemetry.Link{{TraceID: graphTrace, SpanID: "0000000000000001"}}
	b := graphSpan("0000000000000001", "worker", telemetry.KindServer, nil)
	spans := []Span{a, b}
	before, err := json.Marshal(spans)
	if err != nil {
		t.Fatal(err)
	}
	BuildDependencyGraph(graphTrace, spans, DependencyGraphOptions{SelectedSpanID: a.SpanID})
	after, err := json.Marshal(spans)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("graph construction changed its input snapshot")
	}
}
