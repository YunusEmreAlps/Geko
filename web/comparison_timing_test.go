package web

import (
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/storage/sqlite"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

func TestComparisonTimingShowsEachSnapshotScope(t *testing.T) {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "timing-compare.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UTC()
	makeSpan := func(trace, id, parent byte, start, end int) telemetry.Span {
		return telemetry.Span{TraceID: telemetry.TraceID{trace}, ID: telemetry.SpanID{id}, ParentID: telemetry.SpanID{parent},
			Kind: telemetry.KindClient, ServiceName: "api", Name: "POST /checkout",
			StartTime: now.Add(time.Duration(start) * time.Millisecond), EndTime: now.Add(time.Duration(end) * time.Millisecond),
			Attributes: telemetry.Attributes{"http.response.status_code": 200}}
	}
	baseline, source := makeSpan(1, 1, 0, 0, 100), makeSpan(2, 1, 0, 0, 100)
	baseline.Kind, source.Kind = telemetry.KindServer, telemetry.KindServer
	source.StatusCode = telemetry.StatusError
	if err := store.WriteSpans(t.Context(), now, []telemetry.Span{baseline, makeSpan(1, 2, 1, 10, 30),
		source, makeSpan(2, 2, 1, 10, 60), makeSpan(2, 3, 1, 40, 90)}); err != nil {
		t.Fatal(err)
	}
	compared, err := store.TraceComparison(t.Context(), source.TraceID)
	if err != nil || compared.Baseline == nil {
		t.Fatalf("comparison unavailable: %+v %v", compared, err)
	}
	for _, span := range append(compared.SourceSpans, compared.BaselineSpans...) {
		if !span.PositionKnown || span.StartNS == 0 || span.EndNS == 0 || span.SpanID != "0100000000000000" && span.ParentID != "0100000000000000" {
			t.Fatalf("comparison lost timing positions/parent identity: %+v", span)
		}
	}
	mux := http.NewServeMux()
	if err := Register(mux, store, Settings{}); err != nil {
		t.Fatal(err)
	}
	path := "/traces/" + hex.EncodeToString(source.TraceID[:]) + "/compare"
	get := func() string {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path, nil))
		_, rest, found := strings.Cut(w.Body.String(), `aria-label="Observed timing comparison"`)
		markup, _, closed := strings.Cut(rest, `</table>`)
		if w.Code != http.StatusOK || !found || !closed {
			t.Fatalf("observed timing comparison missing: %d", w.Code)
		}
		return markup
	}
	markup := get()
	for _, want := range []string{"Covered by direct children", "Child overlap", "Unattributed", "80ms", "20ms", "0s"} {
		if !strings.Contains(markup, want) {
			t.Errorf("comparison missing %q: %s", want, markup)
		}
	}
	additional := make([]telemetry.Span, 500)
	for i := range additional {
		additional[i] = makeSpan(2, 4, 1, 10, 20)
		binary.LittleEndian.PutUint64(additional[i].ID[:], uint64(i+4))
	}
	if err := store.WriteSpans(t.Context(), now, additional); err != nil {
		t.Fatal(err)
	}
	markup = get()
	if !strings.Contains(markup, "Only part of the retained trace") || !strings.Contains(markup, "20ms") || !strings.Contains(markup, "80ms") {
		t.Fatalf("one partial example hid the other example's retained timing: %s", markup)
	}
}
