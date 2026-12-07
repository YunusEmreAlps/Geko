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

func TestSelectedSpanTimingUsesRetainedSnapshotAndEscapesLinks(t *testing.T) {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "timing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	start := time.Now().UTC()
	traceID := telemetry.TraceID{1}
	span := func(id, parent byte, from, until int, name string) telemetry.Span {
		return telemetry.Span{TraceID: traceID, ID: telemetry.SpanID{id}, ParentID: telemetry.SpanID{parent},
			Kind: telemetry.KindServer, ServiceName: "checkout", Name: name,
			StartTime: start.Add(time.Duration(from) * time.Millisecond), EndTime: start.Add(time.Duration(until) * time.Millisecond)}
	}
	initial := []telemetry.Span{
		span(1, 0, 0, 100, "checkout"), span(2, 1, 10, 60, "<script>alert(1)</script>"),
		span(3, 1, 40, 90, "inventory"), span(4, 2, 20, 55, "nested operation"),
	}
	initial[1].Kind = telemetry.KindClient
	initial[1].Attributes = telemetry.Attributes{"db.system.name": "private-system"}
	if err := store.WriteSpans(t.Context(), start, initial); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := Register(mux, store, Settings{ListenAddr: "127.0.0.1:4318"}); err != nil {
		t.Fatal(err)
	}
	path := "/traces/" + hex.EncodeToString(traceID[:])
	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path+"?span=0100000000000000", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, request)
	if w.Code != http.StatusOK {
		t.Fatalf("trace page = %d: %s", w.Code, w.Body.String())
	}
	_, rest, found := strings.Cut(w.Body.String(), `<details class="span-timing"`)
	markup, _, closed := strings.Cut(rest, `</details>`)
	if !found || !closed {
		t.Fatal("selected span inspector lacks observed timing")
	}
	for _, want := range []string{"Observed timing", "80ms", "20ms", "2", "CPU", "Database client", "db.system.name", "&lt;script&gt;alert(1)&lt;/script&gt;",
		path + "?span=0200000000000000#span-details"} {
		if !strings.Contains(markup, want) {
			t.Errorf("timing missing %q: %s", want, markup)
		}
	}
	if strings.Contains(markup, "nested operation") || strings.Contains(markup, "private-system") || strings.Contains(markup, "<script>") || strings.HasPrefix(markup, " open") {
		t.Fatalf("timing is unsafe, counts descendants, or expands by default: %s", markup)
	}
	// The same inspector must not turn a bounded topology subset into an exact
	// timing claim, even when the selected span is retained and timed correctly.
	additional := make([]telemetry.Span, 500)
	for i := range additional {
		additional[i] = span(5, 1, 10, 20, "partial child")
		binary.LittleEndian.PutUint64(additional[i].ID[:], uint64(i+5))
	}
	if err := store.WriteSpans(t.Context(), start, additional); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path+"?span=0100000000000000", nil))
	_, rest, found = strings.Cut(w.Body.String(), `<details class="span-timing"`)
	markup, _, closed = strings.Cut(rest, `</details>`)
	if w.Code != http.StatusOK || !found || !closed || !strings.Contains(markup, "Only part of the retained trace") ||
		strings.Contains(markup, "Without observed child coverage") {
		t.Fatalf("partial trace claimed exact timing: %d %s", w.Code, markup)
	}
}
