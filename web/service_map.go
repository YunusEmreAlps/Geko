package web

import (
	"fmt"
	"slices"
	"strings"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

type serviceMapView struct {
	ContextLimited                                                                                                 bool
	Nodes                                                                                                          []serviceNode
	Edges                                                                                                          []serviceEdge
	Width, Height, Spans, MissingParents, Services, Observations                                                   int
	OmittedObservations, OmittedLinkCandidates, UnavailableLinkCandidates, InternalLinkCandidates, OmittedEvidence int
	Truncated, MergeEnvironments                                                                                   bool
	EnvironmentToggle                                                                                              string
	SelectedInstances                                                                                              []string
}

type serviceNode struct {
	Name, Label, URL, Environment, Kind, Reason, Target string
	Instances                                           []string
	X, Y, Count, Errors                                 int
	Selected, Observation                               bool
}

type serviceEdge struct {
	Path, Label, Kind      string
	Correlation, Operation bool
	Evidence               []mapEvidenceLink
	OmittedEvidence        int
}

type mapEvidenceLink struct{ URL, Label string }

// serviceMap preserves the presentation helper; production callers supply
// the trace ID and current policy explicitly.
func serviceMap(spans []investigation.Span, selected *investigation.Span, path string, merge bool) serviceMapView {
	return dependencyServiceMap(strings.TrimPrefix(path, "/traces/"), spans, selected, path, merge, true)
}

func dependencyServiceMap(traceID string, spans []investigation.Span, selected *investigation.Span, path string, merge, allowLabels bool) serviceMapView {
	options := investigation.DependencyGraphOptions{MergeEnvironments: merge, AllowCapturedTargetLabels: allowLabels}
	if selected != nil {
		options.SelectedSpanID = selected.SpanID
	}
	graph := investigation.BuildDependencyGraph(traceID, spans, options)
	view := serviceMapView{Spans: graph.Spans, MissingParents: graph.MissingParents, Services: graph.Services, Observations: graph.Observations, Truncated: graph.Truncated, MergeEnvironments: merge,
		OmittedObservations: graph.OmittedObservations, OmittedLinkCandidates: graph.OmittedLinkCandidates, UnavailableLinkCandidates: graph.UnavailableLinkCandidates, InternalLinkCandidates: graph.InternalLinkCandidates, OmittedEvidence: graph.OmittedEvidence}
	nodes := make(map[string]*serviceNode, len(graph.Nodes))
	ids := make([]string, 0, len(graph.Nodes))
	for _, n := range graph.Nodes {
		name := n.Name
		if n.Target != "" {
			name += " · " + n.Target
		}
		label := n.Name
		if n.Label != "" {
			label = n.Label
		}
		if runes := []rune(label); len(runes) > 24 {
			label = string(runes[:21]) + "…"
		}
		environment := n.Environment
		if runes := []rune(environment); len(runes) > 14 {
			environment = string(runes[:13]) + "…"
		}
		nodes[n.ID] = &serviceNode{Name: name, Label: label, URL: spanLink(path, n.Source.SpanID, nil, merge), Environment: environment, Instances: n.Instances, Count: n.Count, Errors: n.Errors, Selected: n.Selected, Observation: n.Kind != investigation.DependencyService, Kind: string(n.Kind), Reason: n.Reason, Target: n.Target}
		if runes := []rune(n.Target); len(runes) > 24 {
			nodes[n.ID].Target = string(runes[:21]) + "…"
		}
		ids = append(ids, n.ID)
	}
	// Correlation is not a causal hierarchy and never determines layout levels.
	incoming := make(map[string]int)
	children := make(map[string][]string)
	for _, e := range graph.Relations {
		if e.Kind == investigation.RelationLink {
			continue
		}
		if !slices.Contains(children[e.From], e.To) {
			incoming[e.To]++
			children[e.From] = append(children[e.From], e.To)
		}
	}
	levels := make(map[string]int)
	var queue []string
	for _, id := range ids {
		if incoming[id] == 0 {
			levels[id] = 0
			queue = append(queue, id)
		}
	}
	walk := func() {
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			for _, child := range children[id] {
				if _, seen := levels[child]; !seen {
					levels[child] = levels[id] + 1
					queue = append(queue, child)
				}
			}
		}
	}
	walk()
	for _, id := range ids {
		if _, seen := levels[id]; !seen {
			levels[id] = 0
			queue = append(queue, id)
			walk()
		}
	}
	rows := make(map[int]int)
	view.Width, view.Height = 640, 176
	for _, id := range ids {
		n := nodes[id]
		level := levels[id]
		n.X, n.Y = 40+level*264, 48+rows[level]*112
		rows[level]++
		view.Width = max(view.Width, n.X+244)
		view.Height = max(view.Height, n.Y+128)
		if n.Selected && !n.Observation {
			view.SelectedInstances = n.Instances
		}
		view.Nodes = append(view.Nodes, *n)
	}
	for _, e := range graph.Relations {
		from, to := nodes[e.From], nodes[e.To]
		x1, y1, x2, y2 := from.X+204, from.Y+40, to.X, to.Y+40
		var route string
		if x2 > x1 {
			route = fmt.Sprintf("M%d %d H%d V%d H%d", x1, y1, (x1+x2)/2, y2, x2)
		} else {
			route = fmt.Sprintf("M%d %d H%d V%d H%d V%d H%d", x1, y1, x1+18, min(from.Y, to.Y)-24, x2-18, y2, x2)
		}
		if e.Kind == investigation.RelationLink {
			// Keep noncausal correlation visually separate when the same service
			// pair also has a different, recorded parent relationship.
			route = fmt.Sprintf("M%d %d V%d H%d V%d H%d V%d", from.X+102, from.Y, from.Y-16, max(from.X, to.X)+228, to.Y-16, to.X+102, to.Y)
		}
		unit := "observed parent-child links"
		connector := " → "
		if e.Kind == investigation.RelationOperation {
			unit = "observed operations"
		}
		if e.Kind == investigation.RelationLink {
			unit = "explicit Span Links (correlation, direction not inferred)"
			connector = " ↔ "
		}
		edge := serviceEdge{Path: route, Label: fmt.Sprintf("%s%s%s: %d %s", from.Name, connector, to.Name, e.Count, unit), Kind: string(e.Kind), Correlation: e.Kind == investigation.RelationLink, Operation: e.Kind == investigation.RelationOperation, OmittedEvidence: e.OmittedEvidence}
		if e.Kind == investigation.RelationParent && e.LinkCount > 0 {
			edge.Label += fmt.Sprintf(" · also %d explicit Span Links (correlation)", e.LinkCount)
		}
		for _, ref := range e.Evidence {
			edge.Evidence = append(edge.Evidence, mapEvidenceLink{URL: spanLink(path, ref.SpanID, nil, merge), Label: ref.SpanID})
		}
		view.Edges = append(view.Edges, edge)
	}
	return view
}
