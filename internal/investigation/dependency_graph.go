package investigation

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"

	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

const (
	maxDependencyObservations = 128
	maxGraphRelations         = 1000
	maxRelationEvidence       = 8
)

type DependencyKind string

const (
	DependencyService   DependencyKind = "Service"
	DependencyDatabase  DependencyKind = "Database"
	DependencyCache     DependencyKind = "Cache"
	DependencyMessaging DependencyKind = "Messaging"
	DependencyHTTP      DependencyKind = "HTTP"
	DependencyRPC       DependencyKind = "RPC"
	DependencyClient    DependencyKind = "Client activity"
)

type DependencyRelationKind string

const (
	RelationParent    DependencyRelationKind = "parent-child"
	RelationOperation DependencyRelationKind = "dependency observation"
	RelationLink      DependencyRelationKind = "Span Link correlation"
)

type DependencyGraphOptions struct {
	SelectedSpanID            string
	MergeEnvironments         bool
	AllowCapturedTargetLabels bool
}

type DependencyReference struct{ TraceID, SpanID string }

type DependencyNode struct {
	Label                             string
	ID, OwnerID                       string
	Kind                              DependencyKind
	Name, Target, Reason, Environment string
	Source                            DependencyReference
	Instances                         []string
	Count, Errors                     int
	Selected                          bool
}

type DependencyRelation struct {
	From, To        string
	Kind            DependencyRelationKind
	Count           int
	Evidence        []DependencyReference
	OmittedEvidence int
	LinkCount       int
}

type DependencyGraph struct {
	Nodes                                                                                                          []DependencyNode
	Relations                                                                                                      []DependencyRelation
	Spans, Services, Observations, MissingParents                                                                  int
	OmittedObservations, OmittedLinkCandidates, UnavailableLinkCandidates, InternalLinkCandidates, OmittedEvidence int
	Truncated                                                                                                      bool
}

type dependencyServiceKey struct{ application, namespace, service, environment string }

func dependencyOwner(s *Span, merge bool) dependencyServiceKey {
	ns, _ := s.ResourceAttributes["service.namespace"].(string)
	k := dependencyServiceKey{s.Application, strings.TrimSpace(ns), s.Service, ""}
	if !merge {
		k.environment, _ = s.ResourceAttributes["deployment.environment.name"].(string)
		if strings.TrimSpace(k.environment) == "" {
			k.environment, _ = s.ResourceAttributes["deployment.environment"].(string)
		}
		k.environment = strings.TrimSpace(k.environment)
	}
	return k
}

func compareDependencyOwners(a, b dependencyServiceKey) int {
	for _, pair := range [][2]string{{a.application, b.application}, {a.namespace, b.namespace}, {a.service, b.service}, {a.environment, b.environment}} {
		if n := cmp.Compare(pair[0], pair[1]); n != 0 {
			return n
		}
	}
	return 0
}

// graphIdentity contains no captured labels in the rendered identifier. Length
// prefixes keep field boundaries unambiguous even for unusual service names.
func graphIdentity(parts ...string) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(strconv.Itoa(len(part)))
		b.WriteByte(':')
		b.WriteString(part)
	}
	id := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(id[:])
}

func graphHasError(s *Span) bool {
	if s.StatusCode == telemetry.StatusError || s.HTTPStatus != nil && *s.HTTPStatus >= 500 {
		return true
	}
	for _, e := range s.Events {
		if e.Name == "exception" {
			return true
		}
	}
	return false
}

func graphPriority(s *Span, selected string) int {
	if s.SpanID == selected {
		return 0
	}
	if graphHasError(s) {
		return 1
	}
	return 2
}

// BuildDependencyGraph derives observations from one retained snapshot. It does
// no I/O, never mutates spans and never equates captured labels with a resource.
func BuildDependencyGraph(traceID string, spans []Span, options DependencyGraphOptions) DependencyGraph {
	g := DependencyGraph{Spans: min(len(spans), MapSpanLimit), Truncated: len(spans) > MapSpanLimit}
	ordered := make([]*Span, g.Spans)
	for i := range ordered {
		ordered[i] = &spans[i]
	}
	slices.SortFunc(ordered, func(a, b *Span) int { return cmp.Compare(a.SpanID, b.SpanID) })
	owners := make(map[dependencyServiceKey]*DependencyNode)
	bySpan := make(map[string]*Span, len(ordered))
	spanNode := make(map[string]string, len(ordered))
	for _, s := range ordered {
		if s.SpanID == "" {
			continue
		}
		if _, exists := bySpan[s.SpanID]; exists {
			continue
		}
		bySpan[s.SpanID] = s
		key := dependencyOwner(s, options.MergeEnvironments)
		n := owners[key]
		if n == nil {
			name := s.Service
			if key.namespace != "" && key.namespace != s.Application {
				name = key.namespace + " / " + name
			}
			if s.Application != "" {
				name = s.Application + " / " + name
			}
			if name == "" {
				name = "Unknown service"
			}
			if key.environment != "" {
				name += " · " + key.environment
			}
			label := s.Service
			if label == "" {
				label = "Unknown service"
			}
			n = &DependencyNode{Label: label, ID: graphIdentity("service", key.application, key.namespace, key.service, key.environment), Kind: DependencyService, Name: name, Environment: key.environment, Source: DependencyReference{traceID, s.SpanID}, Reason: "emitting service"}
			owners[key] = n
		}
		n.Count++
		if graphHasError(s) {
			n.Errors++
		}
		if graphPriority(s, options.SelectedSpanID) < graphPriority(bySpan[n.Source.SpanID], options.SelectedSpanID) {
			n.Source.SpanID = s.SpanID
		}
		n.Selected = n.Selected || s.SpanID == options.SelectedSpanID
		if instance, ok := s.ResourceAttributes["service.instance.id"].(string); ok && instance != "" && instance != "[redacted]" && !slices.Contains(n.Instances, instance) {
			n.Instances = append(n.Instances, instance)
		}
		spanNode[s.SpanID] = n.ID
	}
	keys := make([]dependencyServiceKey, 0, len(owners))
	for k := range owners {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, compareDependencyOwners)
	for _, k := range keys {
		n := owners[k]
		slices.Sort(n.Instances)
		g.Nodes = append(g.Nodes, *n)
	}
	g.Services = len(g.Nodes)
	// Every span can contribute at most one parent edge. Client/server evidence
	// suppresses only that exact client's synthetic target, not other operations.
	satisfied := make(map[string]bool)
	type pair struct {
		from, to string
		kind     DependencyRelationKind
	}
	relations := make(map[pair]int)
	add := func(from, to string, kind DependencyRelationKind, ref DependencyReference) {
		key := pair{from, to, kind}
		index, exists := relations[key]
		if !exists {
			if len(g.Relations) >= maxGraphRelations {
				g.OmittedEvidence++
				return
			}
			index = len(g.Relations)
			relations[key] = index
			g.Relations = append(g.Relations, DependencyRelation{From: from, To: to, Kind: kind})
		}
		r := &g.Relations[index]
		r.Count++
		if !slices.Contains(r.Evidence, ref) {
			if len(r.Evidence) < maxRelationEvidence {
				r.Evidence = append(r.Evidence, ref)
			} else {
				r.OmittedEvidence++
				g.OmittedEvidence++
			}
		}
	}
	priority := slices.Clone(ordered)
	slices.SortStableFunc(priority, func(a, b *Span) int {
		return cmp.Compare(graphPriority(a, options.SelectedSpanID), graphPriority(b, options.SelectedSpanID))
	})
	parentPriority := slices.Clone(ordered)
	effectivePriority := func(s *Span) int {
		rank := graphPriority(s, options.SelectedSpanID)
		if parent, ok := bySpan[s.ParentID]; ok && parent.Kind == telemetry.KindClient && s.Kind == telemetry.KindServer {
			rank = min(rank, graphPriority(parent, options.SelectedSpanID))
		}
		return rank
	}
	slices.SortStableFunc(parentPriority, func(a, b *Span) int { return cmp.Compare(effectivePriority(a), effectivePriority(b)) })
	for _, s := range parentPriority {
		if s.ParentID == "" {
			continue
		}
		parent, ok := bySpan[s.ParentID]
		if !ok {
			g.MissingParents++
			continue
		}
		from, to := spanNode[parent.SpanID], spanNode[s.SpanID]
		if from == to {
			continue
		}
		ref := DependencyReference{traceID, s.SpanID}
		if parent.Kind == telemetry.KindClient && s.Kind == telemetry.KindServer {
			satisfied[parent.SpanID] = true
			ref.SpanID = parent.SpanID
		}
		add(from, to, RelationParent, ref)
	}
	for _, s := range priority {
		if satisfied[s.SpanID] {
			continue
		}
		kind, name, reason := classifyDependency(*s)
		if kind == DependencyService {
			continue
		}
		if g.Observations >= maxDependencyObservations {
			g.OmittedObservations++
			continue
		}
		owner := spanNode[s.SpanID]
		n := DependencyNode{ID: graphIdentity("operation", owner, traceID, s.SpanID, string(kind)), OwnerID: owner, Kind: kind, Name: name, Reason: reason, Source: DependencyReference{traceID, s.SpanID}, Count: 1, Selected: s.SpanID == options.SelectedSpanID}
		if options.AllowCapturedTargetLabels {
			n.Target = dependencyTarget(s.Attributes, kind)
		}
		if graphHasError(s) {
			n.Errors = 1
		}
		g.Nodes = append(g.Nodes, n)
		g.Observations++
		add(owner, n.ID, RelationOperation, n.Source)
	}
	addDependencyLinks(traceID, priority, bySpan, spanNode, &g)
	return g
}
