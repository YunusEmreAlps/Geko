package investigation

import "time"

// AnalyzeComparisonTiming adapts the bounded projection without reading a trace
// again. Older readers must not turn absent positions into epoch-zero intervals.
func AnalyzeComparisonTiming(entry *SpanSummary, spans []ComparisonSpan, retainedCount int) SpanTiming {
	result := SpanTiming{Truncated: retainedCount > len(spans) || len(spans) > MapSpanLimit}
	if entry == nil || entry.SpanID == "" {
		result.Unavailable = "A unique retained entry span is unavailable."
		return result
	}
	if retainedCount < 0 || retainedCount < len(spans) {
		result.Unavailable = "The retained trace scope is unavailable or inconsistent."
		return result
	}
	timed := make([]Span, 0, min(len(spans), MapSpanLimit))
	selected := -1
	for _, span := range spans[:min(len(spans), MapSpanLimit)] {
		if !span.PositionKnown {
			result.Unavailable = "Timestamp positions are unavailable for this reader."
			return result
		}
		timed = append(timed, Span{SpanSummary: span.SpanSummary, ParentID: span.ParentID,
			Kind: span.Kind, Start: time.Unix(0, span.StartNS), End: time.Unix(0, span.EndNS)})
		if span.SpanID == entry.SpanID {
			selected = len(timed) - 1
		}
	}
	if selected < 0 {
		result.Unavailable = "The entry span is not present in the loaded span set."
		return result
	}
	return AnalyzeSpanTiming(&timed[selected], timed, result.Truncated)
}
