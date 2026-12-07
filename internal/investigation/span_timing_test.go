package investigation

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func timingSpan(id, parent string, start, end int64) Span {
	return Span{SpanSummary: SpanSummary{SpanID: id, Operation: id}, ParentID: parent,
		Start: time.Unix(0, start), End: time.Unix(0, end)}
}

func timingValue(t *testing.T, value *int64, want int64) {
	t.Helper()
	if value == nil || *value != want {
		t.Fatalf("timing = %v, want %d ns", value, want)
	}
}

func TestSpanTimingUnionsDirectChildrenWithoutDoubleCounting(t *testing.T) {
	selected := timingSpan("root", "", 0, 100)
	spans := []Span{selected, timingSpan("a", "root", 10, 60), timingSpan("b", "root", 40, 90),
		timingSpan("nested", "a", 20, 55), timingSpan("unrelated", "other", 0, 100)}
	original := append([]Span(nil), spans...)
	got := AnalyzeSpanTiming(&selected, spans, false)
	timingValue(t, got.DurationNS, 100)
	timingValue(t, got.ChildCoveredNS, 80)
	timingValue(t, got.ChildOverlapNS, 20)
	timingValue(t, got.UnaccountedNS, 20)
	if got.DirectChildren != 2 || len(got.Longest) != 2 || got.Longest[0].SpanID != "a" {
		t.Fatalf("direct child ranking = %+v", got)
	}
	if !reflect.DeepEqual(spans, original) {
		t.Fatal("timing calculation reordered the shared snapshot")
	}
}

func TestSpanTimingSerialEmptyAndZeroIntervals(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		end                  int64
		children             []Span
		covered, unaccounted int64
	}{
		{"serial", 100, []Span{timingSpan("a", "root", 10, 30), timingSpan("b", "root", 40, 50)}, 30, 70},
		{"no observed children", 100, nil, 0, 100},
		{"zero duration", 0, []Span{timingSpan("a", "root", 0, 0)}, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := timingSpan("root", "", 0, tc.end)
			got := AnalyzeSpanTiming(&selected, tc.children, false)
			timingValue(t, got.ChildCoveredNS, tc.covered)
			timingValue(t, got.UnaccountedNS, tc.unaccounted)
			timingValue(t, got.ChildOverlapNS, 0)
		})
	}
}

func TestSpanTimingOverlapIsWallTimeNotSumOfDuplicates(t *testing.T) {
	selected := timingSpan("root", "", 0, 100)
	got := AnalyzeSpanTiming(&selected, []Span{timingSpan("a", "root", 0, 100),
		timingSpan("b", "root", 0, 100), timingSpan("c", "root", 0, 100)}, false)
	timingValue(t, got.ChildCoveredNS, 100)
	timingValue(t, got.ChildOverlapNS, 100)
	timingValue(t, got.UnaccountedNS, 0)
}

func TestSpanTimingSuppressesAttributionForPartialAndMalformedData(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selected  Span
		children  []Span
		truncated bool
	}{
		{"truncated", timingSpan("root", "", 0, 100), []Span{timingSpan("a", "root", 10, 50)}, true},
		{"reversed parent", timingSpan("root", "", 100, 0), nil, false},
		{"out of range time", Span{SpanSummary: SpanSummary{SpanID: "root"}, Start: time.Time{}, End: time.Now()}, nil, false},
		{"reversed child", timingSpan("root", "", 0, 100), []Span{timingSpan("a", "root", 50, 10)}, false},
		{"child outside parent", timingSpan("root", "", 0, 100), []Span{timingSpan("a", "root", -5, 110)}, false},
		{"parent cycle", timingSpan("root", "a", 0, 100), []Span{timingSpan("a", "root", 10, 50)}, false},
		{"self parent", timingSpan("root", "root", 0, 100), nil, false},
		{"duplicate identity", timingSpan("root", "", 0, 100), []Span{timingSpan("a", "root", 10, 50), timingSpan("a", "root", 20, 60)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AnalyzeSpanTiming(&tc.selected, tc.children, tc.truncated)
			if got.ChildCoveredNS != nil || got.ChildOverlapNS != nil || got.UnaccountedNS != nil || got.Unavailable == "" {
				t.Fatalf("partial/invalid timing claimed exact attribution: %+v", got)
			}
		})
	}
}

func TestSpanTimingBoundsRankingAndInput(t *testing.T) {
	selected := timingSpan("root", "unknown", 0, 1000)
	spans := make([]Span, MapSpanLimit+1)
	for i := range spans {
		spans[i] = timingSpan(fmt.Sprintf("%04d", i), "root", 0, int64(i+1))
	}
	got := AnalyzeSpanTiming(&selected, spans, false)
	if !got.Truncated || got.ChildCoveredNS != nil || got.DirectChildren != MapSpanLimit || len(got.Longest) != 5 {
		t.Fatalf("unbounded/partial snapshot: %+v", got)
	}
	if got.Longest[0].SpanID != "0499" || !got.MissingParent {
		t.Fatalf("ranking/unknown parent lost: %+v", got)
	}
	if got := AnalyzeSpanTiming(nil, spans, false); got.Unavailable == "" {
		t.Fatal("missing selection claimed timing")
	}
}

func BenchmarkAnalyzeSpanTiming(b *testing.B) {
	selected := timingSpan("root", "", 0, 1000)
	spans := make([]Span, MapSpanLimit)
	for i := range spans {
		spans[i] = timingSpan(fmt.Sprintf("%04d", i), "root", int64(i), int64(i+10))
	}
	b.ReportAllocs()
	for b.Loop() {
		AnalyzeSpanTiming(&selected, spans, false)
	}
}
