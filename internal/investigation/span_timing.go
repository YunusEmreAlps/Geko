package investigation

import (
	"cmp"
	"slices"
	"time"
)

// SpanTiming describes recorded direct-child intervals, not CPU time or a
// causal critical path. Missing telemetry can never be inferred from this set.
type SpanTiming struct {
	DurationNS, ChildCoveredNS, ChildOverlapNS, UnaccountedNS *int64
	DirectChildren                                            int
	Truncated, MissingParent                                  bool
	Unavailable                                               string
	Longest                                                   []SpanSummary
}

type timingEvent struct {
	at     int64
	change int
}

// AnalyzeSpanTiming never mutates spans or expands the existing topology limit.
// Attribution is withheld if the snapshot is truncated or timestamps/parent
// identities make the selected span's interval relationships unreliable.
func AnalyzeSpanTiming(selected *Span, spans []Span, truncated bool) SpanTiming {
	result := SpanTiming{Truncated: truncated || len(spans) > MapSpanLimit}
	if selected == nil || selected.SpanID == "" {
		result.Unavailable = "Select a retained span to inspect its timing."
		return result
	}
	start, end, valid := spanInterval(*selected)
	if !valid {
		result.Unavailable = "The selected span has unavailable or invalid timestamps."
		return result
	}
	duration := end - start
	result.DurationNS = &duration
	byID := make(map[string]*Span, min(len(spans), MapSpanLimit))
	for i := range spans[:min(len(spans), MapSpanLimit)] {
		span := &spans[i]
		if _, exists := byID[span.SpanID]; exists {
			result.Unavailable = "The retained span set contains duplicate identities."
			return result
		}
		byID[span.SpanID] = span
	}
	byID[selected.SpanID] = selected
	seen := make(map[string]bool)
	for current := selected; ; {
		if seen[current.SpanID] {
			result.Unavailable = "The recorded parent relationships contain a cycle."
			return result
		}
		seen[current.SpanID] = true
		if current.ParentID == "" {
			break
		}
		parent, exists := byID[current.ParentID]
		if !exists {
			result.MissingParent = true
			break
		}
		current = parent
	}
	events := make([]timingEvent, 0, len(byID)*2)
	for id, span := range byID {
		if id == selected.SpanID || span.ParentID != selected.SpanID {
			continue
		}
		result.DirectChildren++
		childStart, childEnd, valid := spanInterval(*span)
		if !valid {
			result.Unavailable = "A direct child has invalid timestamps; interval totals are unavailable."
			continue
		}
		childDuration := childEnd - childStart
		summary := span.SpanSummary
		summary.DurationNS = &childDuration
		result.Longest = append(result.Longest, summary)
		if childStart < start || childEnd > end {
			result.Unavailable = "A direct child extends outside this span; clock differences or asynchronous work may affect timing."
			continue
		}
		events = append(events, timingEvent{childStart, 1}, timingEvent{childEnd, -1})
	}
	slices.SortFunc(result.Longest, func(a, b SpanSummary) int {
		if order := cmp.Compare(*b.DurationNS, *a.DurationNS); order != 0 {
			return order
		}
		return cmp.Compare(a.SpanID, b.SpanID)
	})
	result.Longest = result.Longest[:min(len(result.Longest), 5)]
	if result.Truncated {
		result.Unavailable = "Only part of the retained trace is loaded; interval totals are unavailable."
	}
	if result.Unavailable != "" {
		return result
	}
	slices.SortFunc(events, func(a, b timingEvent) int { return cmp.Compare(a.at, b.at) })
	var covered, overlap int64
	active, previous := 0, start
	for _, event := range events {
		elapsed := event.at - previous
		if active > 0 {
			covered += elapsed
		}
		if active > 1 {
			overlap += elapsed
		}
		active += event.change
		previous = event.at
	}
	unaccounted := duration - covered
	result.ChildCoveredNS, result.ChildOverlapNS, result.UnaccountedNS = &covered, &overlap, &unaccounted
	return result
}

func spanInterval(span Span) (int64, int64, bool) {
	start, end := span.Start.UnixNano(), span.End.UnixNano()
	// UnixNano is undefined outside its int64 range; reject failed round trips.
	valid := time.Unix(0, start).Equal(span.Start) && time.Unix(0, end).Equal(span.End) && DurationNS(start, end) != nil
	return start, end, valid
}
