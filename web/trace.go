package web

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YunusEmreAlps/geko/internal/access"
	"github.com/YunusEmreAlps/geko/internal/api"
	"github.com/YunusEmreAlps/geko/internal/audit"
	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

type traceView struct {
	BackURL, CompareURL string
	Wide                bool
	ReaderURL           string
	Trace               investigation.TraceSummary
	Rows                []waterfallRow
	Selected            *investigation.Span
	Parent, First, Next string
	Window              string
	MissingSpan         bool
	ServiceMap          serviceMapView
	Evidence            []evidenceRow
	FeaturedEvidence    *evidenceRow
	OtherEvidence       []evidenceRow
	ExpandEvidence      bool
	EvidenceFirst       string
	EvidenceNext        string
	BugEvidence         string
	TraceLink           string
	TraceLinkName       string
	CanTriage           bool
	Timing              investigation.SpanTiming
	TimingChildren      []timingChildRow
}

type timingChildRow struct {
	investigation.SpanSummary
	URL, Category, CategoryReason string
}

type evidenceRow struct {
	investigation.Evidence
	URL      string
	Selected bool
}

type waterfallRow struct {
	investigation.Span
	URL, Signal string
	Depth       int
	X, Width    int
	Selected    bool
}

func (d *dashboard) findTrace(w http.ResponseWriter, r *http.Request) {
	id, err := api.ParseTraceID(strings.TrimSpace(r.URL.Query().Get("trace_id")))
	if err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid trace ID", err.Error())
		return
	}
	http.Redirect(w, r, "/traces/"+hex.EncodeToString(id[:]), http.StatusSeeOther)
}

func (d *dashboard) trace(w http.ResponseWriter, r *http.Request) {
	id, err := api.ParseTraceID(r.PathValue("traceID"))
	if err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid trace ID", err.Error())
		return
	}
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid trace link", "Open the trace again from the failures page.")
		return
	}
	params.Set("limit", "50")
	_, cursor, err := api.ParsePagination(params, len(telemetry.SpanID{}))
	if err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid trace page", err.Error())
		return
	}
	rawSpanID := params.Get("span")
	spanID, valid := parseSpanID(rawSpanID)
	if rawSpanID != "" && !valid {
		d.problem(w, r, http.StatusBadRequest, "Invalid span ID", "A span ID must contain 16 hexadecimal characters and be nonzero.")
		return
	}
	var evidenceAfter *telemetry.SpanID
	if raw := params.Get("evidence_after"); raw != "" {
		anchor, ok := parseSpanID(raw)
		if !ok {
			d.problem(w, r, http.StatusBadRequest, "Invalid evidence page", "Open the trace again from the failures page.")
			return
		}
		evidenceAfter = &anchor
	}
	d.withQuery(w, r, func(ctx context.Context) {
		view := traceView{}
		filter := investigation.TraceDetailFilter{After: cursor, EvidenceAfter: evidenceAfter}
		if rawSpanID != "" {
			filter.Selected = &spanID
		}
		details, err := d.store.TraceDetails(ctx, id, filter)
		if errors.Is(err, investigation.ErrTraceNotFound) {
			d.traceMissing(w, r, hex.EncodeToString(id[:]))
			return
		}
		if err != nil {
			d.unavailable(w, r, ctx)
			return
		}
		summary, page, cursor := details.Summary, details.Waterfall, details.After
		path := "/traces/" + summary.TraceID
		view.Selected = details.Selected
		view.MissingSpan = filter.Selected != nil && view.Selected == nil
		view.Trace = summary
		if summary.Evidence != nil {
			links := maps.Clone(params)
			links.Del("limit")
			for _, item := range details.Evidence {
				link := maps.Clone(links)
				link.Del("cursor")
				link.Set("span", item.SpanID)
				view.Evidence = append(view.Evidence, evidenceRow{
					Evidence: item, URL: route(path, link) + "#span-details",
					Selected: view.Selected != nil && view.Selected.SpanID == item.SpanID,
				})
			}
			featured := *summary.Evidence
			if filter.Selected != nil && view.Selected != nil && signal(*view.Selected) != "" && view.Selected.SpanID != featured.SpanID {
				// The selected evidence can be outside the current evidence page.
				// Use the same snapshot's span; do not add another database query.
				featured = investigation.Evidence{SpanSummary: view.Selected.SpanSummary, Classification: signal(*view.Selected)}
				for _, event := range view.Selected.Events {
					if event.Name == "exception" {
						featured.ExceptionMessage, _ = event.Attributes["exception.message"].(string)
						featured.ExceptionType, _ = event.Attributes["exception.type"].(string)
						featured.ExceptionHash, _ = event.Attributes["exception.message_hash"].(string)
						break
					}
				}
			}
			link := maps.Clone(links)
			link.Del("cursor")
			link.Set("span", featured.SpanID)
			view.FeaturedEvidence = &evidenceRow{Evidence: featured, URL: route(path, link) + "#span-details", Selected: view.Selected != nil && view.Selected.SpanID == featured.SpanID}
			for _, item := range view.Evidence {
				if item.SpanID != featured.SpanID {
					view.OtherEvidence = append(view.OtherEvidence, item)
				}
			}
			view.ExpandEvidence = evidenceAfter != nil
			if evidenceAfter != nil {
				links.Del("evidence_after")
				view.EvidenceFirst = route(path, links) + "#evidence"
			}
			if details.EvidenceNext != "" {
				links.Set("evidence_after", details.EvidenceNext)
				view.EvidenceNext = route(path, links) + "#evidence"
			}
		}
		mergeEnvironments := params.Get("environments") == "merged"
		view.ServiceMap = dependencyServiceMap(summary.TraceID, details.MapSpans, view.Selected, path, mergeEnvironments, d.currentSettings().Redaction != "strict")
		toggle := maps.Clone(params)
		toggle.Del("limit")
		if mergeEnvironments {
			toggle.Del("environments")
		} else {
			toggle.Set("environments", "merged")
		}
		view.ServiceMap.EnvironmentToggle = route(path, toggle) + "#service-map"
		view.ServiceMap.Truncated = summary.Window != nil && summary.Window.SpanCount > len(details.MapSpans)
		view.Timing = investigation.AnalyzeSpanTiming(view.Selected, details.MapSpans, view.ServiceMap.Truncated)
		for _, child := range view.Timing.Longest {
			row := timingChildRow{SpanSummary: child, URL: spanLink(path, child.SpanID, nil, mergeEnvironments)}
			for _, span := range details.MapSpans {
				if span.SpanID == child.SpanID {
					row.Category, row.CategoryReason = timingCategory(span)
					break
				}
			}
			view.TimingChildren = append(view.TimingChildren, row)
		}
		view.Rows = waterfall(page.Items, summary.Window, view.Selected, path, cursor, mergeEnvironments)
		if summary.Window != nil {
			ns := summary.Window.End.Sub(summary.Window.Start).Nanoseconds()
			view.Window = formatDuration(&ns)
		}
		if view.Selected != nil && view.Selected.ParentID != "" {
			view.Parent = spanLink(path, view.Selected.ParentID, nil, mergeEnvironments)
		}
		if cursor != nil {
			view.First = traceRoute(path, url.Values{}, mergeEnvironments)
		}
		if page.Next != nil {
			view.Next = traceRoute(path, url.Values{"cursor": {api.EncodeCursor(page.Next)}}, mergeEnvironments)
		}
		view.BugEvidence = traceBugEvidence(d.baseURL(r), summary)
		view.CanTriage = d.caller(r).Role >= access.RoleTriager
		settings := d.currentSettings()
		view.TraceLink, view.TraceLinkName = traceLink(settings.TraceLinkURL, summary.TraceID), settings.TraceLinkName
		view.CompareURL = path + "/compare"
		view.preserveReturn(params.Get("return"))
		view.Wide = params.Get("reading") == "wide"
		if view.Wide {
			view.preserveReading()
		}
		reader := maps.Clone(params)
		reader.Del("limit")
		if view.Selected != nil {
			reader.Set("span", view.Selected.SpanID)
		}
		if view.Wide {
			reader.Del("reading")
		} else {
			reader.Set("reading", "wide")
		}
		view.ReaderURL = route(path, reader) + "#span-details"
		d.render(w, r, http.StatusOK, "trace", "Trace details", view)
	})
}

func parseSpanID(raw string) (telemetry.SpanID, bool) {
	var id telemetry.SpanID
	if len(raw) != hex.EncodedLen(len(id)) {
		return id, false
	}
	_, err := hex.Decode(id[:], []byte(raw))
	return id, err == nil && id != (telemetry.SpanID{})
}

func traceRoute(path string, params url.Values, mergeEnvironments bool) string {
	if mergeEnvironments {
		params.Set("environments", "merged")
	}
	return route(path, params)
}

func spanLink(path, span string, cursor *investigation.Cursor, mergeEnvironments bool) string {
	params := url.Values{"span": {span}}
	if cursor != nil {
		params.Set("cursor", api.EncodeCursor(cursor))
	}
	return traceRoute(path, params, mergeEnvironments) + "#span-details"
}

func evidenceLink(trace investigation.TraceSummary) string {
	path := "/traces/" + trace.TraceID
	if trace.Evidence == nil {
		return path
	}
	return spanLink(path, trace.Evidence.SpanID, nil, false)
}

func waterfall(spans []investigation.Span, window *investigation.TraceWindow, selected *investigation.Span, path string, cursor *investigation.Cursor, mergeEnvironments bool) []waterfallRow {
	present := make(map[string]bool, len(spans))
	children := make(map[string][]investigation.Span, len(spans))
	for _, span := range spans {
		present[span.SpanID] = true
		children[span.ParentID] = append(children[span.ParentID], span)
	}
	rows := make([]waterfallRow, 0, len(spans))
	seen := make(map[string]bool, len(spans))
	var add func(investigation.Span, int)
	add = func(span investigation.Span, depth int) {
		if seen[span.SpanID] {
			return
		}
		seen[span.SpanID] = true
		x, width := barPosition(span, window)
		rows = append(rows, waterfallRow{
			Span: span, URL: spanLink(path, span.SpanID, cursor, mergeEnvironments), Signal: signal(span), Depth: min(depth, 6),
			X: x, Width: width, Selected: selected != nil && span.SpanID == selected.SpanID,
		})
		for _, child := range children[span.SpanID] {
			add(child, depth+1)
		}
	}
	for _, span := range spans {
		if !present[span.ParentID] {
			add(span, 0)
		}
	}
	for _, span := range spans {
		add(span, 0) // Keep rows visible if malformed parent links form a cycle.
	}
	return rows
}

func barPosition(span investigation.Span, window *investigation.TraceWindow) (int, int) {
	if window == nil || !window.End.After(window.Start) {
		return 0, 4
	}
	total := float64(window.End.Sub(window.Start))
	offset := int(1000 * float64(span.Start.Sub(window.Start)) / total)
	end := int(1000 * float64(span.End.Sub(window.Start)) / total)
	x := min(max(offset, 0), 996)
	return x, min(max(end-x, 4), 1000-x)
}

func signal(span investigation.Span) string {
	for _, event := range span.Events {
		if event.Name == "exception" {
			return "exception"
		}
	}
	if span.HTTPStatus != nil && *span.HTTPStatus >= 500 {
		return "http_5xx"
	}
	if span.StatusCode == telemetry.StatusError {
		return "span_error"
	}
	return ""
}

// failureTitle names a failure group by its exception type, or by its
// classification when the type is a generic Go error wrapper.
func failureTitle(kind, value string) string {
	if kind = investigation.NamedExceptionType(kind); kind != "" {
		return kind
	}
	return classification(value)
}

func classification(value string) string {
	switch value {
	case "exception":
		return "Exception"
	case "http_5xx":
		return "HTTP 5xx"
	case "span_error":
		return "Span error"
	default:
		return "None observed"
	}
}

func outcome(trace investigation.TraceSummary) string {
	if trace.EntrySpan == nil || trace.EntrySpan.HTTPStatus == nil {
		return "Unknown"
	}
	return fmt.Sprintf("HTTP %d", *trace.EntrySpan.HTTPStatus)
}

func outcomeClass(trace investigation.TraceSummary) string {
	if trace.EntrySpan != nil && trace.EntrySpan.HTTPStatus != nil {
		code := *trace.EntrySpan.HTTPStatus
		if code >= 400 && code < 500 {
			return "client_error"
		}
	}
	return trace.HTTPOutcome
}

func formatTimestamp(t time.Time) string {
	return t.UTC().Format("02 Jan 2006, 15:04:05 UTC")
}

// formatAge says how long before now t was. dashboard.js applies the same
// rules to keep open pages current.
func formatAge(t, now time.Time) string {
	switch d := now.Sub(t); {
	case d < 45*time.Second:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", max(1, int(d/time.Minute)))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(d/time.Hour))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%d d ago", int(d/(24*time.Hour)))
	}
	if t.UTC().Year() == now.UTC().Year() {
		return t.UTC().Format("02 Jan")
	}
	return t.UTC().Format("02 Jan 2006")
}

func formatDuration(ns *int64) string {
	if ns == nil {
		return "Unavailable"
	}
	d := time.Duration(*ns)
	switch {
	case d >= time.Second:
		d = d.Round(time.Millisecond)
	case d >= time.Millisecond:
		d = d.Round(time.Microsecond)
	}
	return d.String()
}

func formatSize(n int64) string {
	const kib, mib, gib = 1 << 10, 1 << 20, 1 << 30
	switch {
	case n >= gib:
		return fmt.Sprintf("%.1f GiB", float64(n)/gib)
	case n >= mib:
		return fmt.Sprintf("%.1f MiB", float64(n)/mib)
	case n >= kib:
		return fmt.Sprintf("%.1f KiB", float64(n)/kib)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// changeTracePin pins or unpins a trace, then returns to it.
func (d *dashboard) changeTracePin(w http.ResponseWriter, r *http.Request) {
	id, err := api.ParseTraceID(r.PathValue("traceID"))
	if err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid trace ID", err.Error())
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		d.problem(w, r, http.StatusBadRequest, "Invalid request", "Reload the page and try again.")
		return
	}
	pinned := r.PostForm.Get("pinned")
	if pinned != "true" && pinned != "false" {
		d.problem(w, r, http.StatusBadRequest, "Invalid pin change", "Open the trace again and try again.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err = d.store.SetTracePin(ctx, id, pinned == "true", d.changedBy(r), time.Now())
	if errors.Is(err, investigation.ErrTraceNotFound) {
		d.problem(w, r, http.StatusNotFound, "Trace not found", "This trace is unavailable in the local database.")
		return
	}
	if err != nil {
		d.writeFailed(w, r, ctx, err)
		return
	}
	action := "trace.unpin"
	if pinned == "true" {
		action = "trace.pin"
	}
	trace := hex.EncodeToString(id[:])
	d.settings.Audit.Record(r.Context(), r, audit.Event{Action: action, Target: trace})
	http.Redirect(w, r, "/traces/"+trace, http.StatusSeeOther)
}
