package investigation

import (
	"encoding/json"
	"strings"
	"testing"
)

func comparisonInterval(id, parent string, start, end int64) ComparisonSpan {
	return ComparisonSpan{SpanSummary: SpanSummary{SpanID: id}, ParentID: parent,
		StartNS: start, EndNS: end, PositionKnown: true}
}

func TestComparisonTimingUsesPositionsAndEachTraceOwnScope(t *testing.T) {
	entry := &SpanSummary{SpanID: "root"}
	source := []ComparisonSpan{comparisonInterval("root", "", 0, 100),
		comparisonInterval("a", "root", 10, 60), comparisonInterval("b", "root", 40, 90)}
	baseline := []ComparisonSpan{comparisonInterval("root", "", 1000, 1100), comparisonInterval("a", "root", 1010, 1030)}
	got := AnalyzeComparisonTiming(entry, source, len(source))
	timingValue(t, got.ChildCoveredNS, 80)
	timingValue(t, got.ChildOverlapNS, 20)
	timingValue(t, got.UnaccountedNS, 20)
	if got := AnalyzeComparisonTiming(entry, source, len(source)+1); !got.Truncated || got.ChildCoveredNS != nil {
		t.Fatalf("partial source claimed exact timing: %+v", got)
	}
	got = AnalyzeComparisonTiming(entry, baseline, len(baseline))
	timingValue(t, got.ChildCoveredNS, 20)
	timingValue(t, got.ChildOverlapNS, 0)
	timingValue(t, got.UnaccountedNS, 80)
}

func TestComparisonTimingDoesNotInventPositionsForOlderReaders(t *testing.T) {
	entry := &SpanSummary{SpanID: "root"}
	for _, spans := range [][]ComparisonSpan{
		nil,
		{{SpanSummary: *entry}},
		{comparisonInterval("different", "", 0, 100)},
		{comparisonInterval("root", "", 100, 0)},
	} {
		got := AnalyzeComparisonTiming(entry, spans, len(spans))
		if got.Unavailable == "" || got.ChildCoveredNS != nil {
			t.Fatalf("unknown positions became exact timing: %+v", got)
		}
	}
	got := AnalyzeComparisonTiming(entry, []ComparisonSpan{comparisonInterval("root", "", 0, 0)}, 1)
	timingValue(t, got.ChildCoveredNS, 0)
	timingValue(t, got.UnaccountedNS, 0)
	if got := AnalyzeComparisonTiming(nil, nil, 0); got.Unavailable == "" {
		t.Fatal("absent entry claimed timing")
	}
	if got := AnalyzeComparisonTiming(entry, []ComparisonSpan{comparisonInterval("root", "", 0, 100)}, -1); got.Unavailable == "" {
		t.Fatal("unknown retained scope claimed timing")
	}
}

func TestComparisonPositionsDoNotChangeExistingJSONFields(t *testing.T) {
	span := comparisonInterval("root", "parent", 1234, 5678)
	body, err := json.Marshal(span)
	if err != nil {
		t.Fatal(err)
	}
	for _, internal := range []string{"ParentID", "StartNS", "EndNS", "PositionKnown", "1234", "5678", "parent"} {
		if strings.Contains(string(body), internal) {
			t.Fatalf("internal timing field changed the comparison wire data: %s", body)
		}
	}
}
