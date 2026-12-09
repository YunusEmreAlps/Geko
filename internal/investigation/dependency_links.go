package investigation

import (
	"strings"
)

const maxRenderedLinkRelations = 256

type dependencyPair struct{ from, to string }

func addDependencyLinks(traceID string, spans []*Span, bySpan map[string]*Span, serviceNodes map[string]string, g *DependencyGraph) {
	if !validGraphHex(traceID, 32) {
		return
	}
	hasLinks := false
	for _, s := range spans {
		if len(s.OTel.Links) > 0 {
			hasLinks = true
			break
		}
	}
	if !hasLinks {
		return
	}
	endpoint := make(map[string]string, len(serviceNodes))
	for id, node := range serviceNodes {
		endpoint[id] = node
	}
	for _, n := range g.Nodes {
		if n.Kind != DependencyService {
			endpoint[n.Source.SpanID] = n.ID
		}
	}
	parentNodes := make(map[dependencyPair]int)
	for i, r := range g.Relations {
		if r.Kind == RelationParent {
			parentNodes[dependencyPair{r.From, r.To}] = i
		}
	}
	// Match the exact retained span pair before projecting onto service or
	// operation nodes. Equal service pairs do not imply equal relationships.
	parents := make(map[dependencyPair]int)
	for _, s := range spans {
		if parent, ok := bySpan[s.ParentID]; ok {
			if i, exists := parentNodes[dependencyPair{serviceNodes[parent.SpanID], serviceNodes[s.SpanID]}]; exists {
				parents[dependencyPair{parent.SpanID, s.SpanID}] = i
			}
		}
	}
	correlations := make(map[dependencyPair]int)
	// Reuse per-source deduplication tables: retaining 64,000 candidates is
	// unnecessary, and allocating fresh maps for every source amplifies GC.
	seen := make(map[DependencyReference]bool, 128)
	seenEvidence := make(map[int]bool, 128)
	for _, s := range spans {
		links := s.OTel.Links
		if len(links) > 128 {
			g.OmittedLinkCandidates += len(links) - 128
			links = links[:128]
		}
		clear(seen)
		clear(seenEvidence)
		for _, link := range links {
			ref := DependencyReference{strings.ToLower(link.TraceID), strings.ToLower(link.SpanID)}
			if seen[ref] {
				continue
			}
			seen[ref] = true
			if !validGraphHex(ref.TraceID, 32) || !validGraphHex(ref.SpanID, 16) || ref.TraceID != traceID {
				g.UnavailableLinkCandidates++
				continue
			}
			if _, ok := bySpan[ref.SpanID]; !ok {
				g.UnavailableLinkCandidates++
				continue
			}
			// An overlap qualifies the observed parent edge; its operation count
			// stays unchanged. A link never reverses that parent evidence.
			index, parent := parents[dependencyPair{s.SpanID, ref.SpanID}]
			if !parent {
				index, parent = parents[dependencyPair{ref.SpanID, s.SpanID}]
			}
			if !parent {
				from, to := endpoint[s.SpanID], endpoint[ref.SpanID]
				if from == "" || to == "" || from == to {
					g.InternalLinkCandidates++
					continue
				}
				if from > to {
					from, to = to, from
				}
				key := dependencyPair{from, to}
				var exists bool
				index, exists = correlations[key]
				if !exists {
					if len(correlations) >= maxRenderedLinkRelations || len(g.Relations) >= maxGraphRelations {
						g.OmittedLinkCandidates++
						continue
					}
					index = len(g.Relations)
					correlations[key] = index
					g.Relations = append(g.Relations, DependencyRelation{From: from, To: to, Kind: RelationLink})
				}
			}
			r := &g.Relations[index]
			r.LinkCount++
			if !parent {
				r.Count++
			}
			if seenEvidence[index] {
				continue
			}
			seenEvidence[index] = true
			evidence := DependencyReference{traceID, s.SpanID}
			found := false
			for _, existing := range r.Evidence {
				if existing == evidence {
					found = true
					break
				}
			}
			if !found {
				if len(r.Evidence) < maxRelationEvidence {
					r.Evidence = append(r.Evidence, evidence)
				} else {
					r.OmittedEvidence++
					g.OmittedEvidence++
				}
			}
		}
	}
}

func validGraphHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	nonzero := false
	for i := range len(value) {
		c := value[i]
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F') {
			return false
		}
		nonzero = nonzero || c != '0'
	}
	return nonzero
}
