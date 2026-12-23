package sqlite

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

func TestGroupStateLifecycle(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "states.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	received := time.Unix(1_700_000_000, 0).UTC()
	if err := store.WriteSpans(ctx, received, []telemetry.Span{failingSpan(1)}); err != nil {
		t.Fatal(err)
	}
	groups := func(state investigation.GroupState) []investigation.FailureGroup {
		t.Helper()
		result, err := store.FailureGroups(ctx, investigation.FailureFilter{Limit: 10, GroupState: state}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return result.Items
	}
	open := groups("")
	if len(open) != 1 || open[0].State != investigation.GroupOpen || open[0].StateChanged != nil {
		t.Fatalf("open groups = %+v", open)
	}
	key := open[0].Key

	resolvedAt := received.Add(time.Minute)
	if err := store.SetGroupState(ctx, key, investigation.GroupResolved, "", "qa@example.com", resolvedAt); err != nil {
		t.Fatal(err)
	}
	if got := groups(""); len(got) != 0 {
		t.Fatalf("resolved group still open: %+v", got)
	}
	if got := groups(investigation.GroupResolved); len(got) != 1 || got[0].State != investigation.GroupResolved || !got[0].StateChanged.Equal(resolvedAt) ||
		got[0].ChangedBy != "qa@example.com" {
		t.Fatalf("resolved groups = %+v", got)
	}

	// A matching trace received after resolution reopens the group.
	if err := store.WriteSpans(ctx, resolvedAt.Add(time.Minute), []telemetry.Span{failingSpan(2)}); err != nil {
		t.Fatal(err)
	}
	if got := groups(""); len(got) != 1 || got[0].State != investigation.GroupReopened || got[0].Count != 2 {
		t.Fatalf("reopened groups = %+v", got)
	}
	if got := groups(investigation.GroupResolved); len(got) != 0 {
		t.Fatalf("reopened group listed as resolved: %+v", got)
	}

	if notified, err := store.GroupNotified(ctx, key); err != nil || !notified.IsZero() {
		t.Fatalf("notified = %v, %v", notified, err)
	}
	if err := store.MarkGroupNotified(ctx, key, resolvedAt.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if notified, err := store.GroupNotified(ctx, key); err != nil || !notified.Equal(resolvedAt.Add(2*time.Minute)) {
		t.Fatalf("notified = %v, %v", notified, err)
	}

	if err := store.SetGroupState(ctx, key, investigation.GroupMuted, "", "", resolvedAt.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := groups(""); len(got) != 0 {
		t.Fatalf("muted group open: %+v", got)
	}
	if got := groups(investigation.GroupMuted); len(got) != 1 || got[0].State != investigation.GroupMuted {
		t.Fatalf("muted groups = %+v", got)
	}
	if got := groups(investigation.GroupAll); len(got) != 1 {
		t.Fatalf("all groups = %+v", got)
	}

	if err := store.SetGroupState(ctx, key, investigation.GroupOpen, "", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := groups(""); len(got) != 1 || got[0].State != investigation.GroupOpen {
		t.Fatalf("reopened by user = %+v", got)
	}
	if err := store.SetGroupState(ctx, key, investigation.GroupReopened, "", "", time.Now()); err == nil {
		t.Fatal("accepted reopened as a stored state")
	}

	// Retention removes states with the last of the group's traces.
	if err := store.SetGroupState(ctx, key, investigation.GroupMuted, "", "", received); err != nil {
		t.Fatal(err)
	}
	if err := store.Prune(ctx, received.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var states int
	if err := store.read.QueryRowContext(ctx, "SELECT count(*) FROM group_states").Scan(&states); err != nil || states != 0 {
		t.Fatalf("group states after prune = %d, %v", states, err)
	}
}

func failingSpan(traceID byte) telemetry.Span {
	span := testSpan(traceID, 1, "api", 503)
	span.StatusCode = telemetry.StatusError
	return span
}

func TestResolvedInVersion(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "versions.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	versioned := func(traceID byte, version string) []telemetry.Span {
		span := failingSpan(traceID)
		span.ResourceAttributes = telemetry.Attributes{"service.version": version}
		return []telemetry.Span{span}
	}
	received := time.Unix(1_700_000_000, 0).UTC()
	if err := store.WriteSpans(ctx, received, versioned(1, "1.1.0")); err != nil {
		t.Fatal(err)
	}
	groups := func() []investigation.FailureGroup {
		t.Helper()
		result, err := store.FailureGroups(ctx, investigation.FailureFilter{Limit: 10, GroupState: investigation.GroupAll}, nil)
		if err != nil || len(result.Items) != 1 {
			t.Fatalf("groups = %+v, %v", result, err)
		}
		return result.Items
	}
	key := groups()[0].Key
	if err := store.SetGroupState(ctx, key, investigation.GroupMuted, "1.2.0", "", received); err == nil {
		t.Fatal("accepted a version for a muted group")
	}
	if err := store.SetGroupState(ctx, key, investigation.GroupResolved, "1.2.0", "", received.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	// Instances still running the old version don't reopen the group.
	if err := store.WriteSpans(ctx, received.Add(2*time.Minute), versioned(2, "1.1.0")); err != nil {
		t.Fatal(err)
	}
	if got := groups()[0]; got.State != investigation.GroupResolved || got.ResolvedVersion != "1.2.0" || got.Count != 2 {
		t.Fatalf("after an old-version trace = %+v", got)
	}
	if err := store.WriteSpans(ctx, received.Add(3*time.Minute), versioned(3, "1.2.0")); err != nil {
		t.Fatal(err)
	}
	if got := groups()[0]; got.State != investigation.GroupReopened {
		t.Fatalf("after a fixed-version trace = %+v", got)
	}
}

func TestGroupNote(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "notes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	received := time.Unix(1_700_000_000, 0).UTC()
	if err := store.WriteSpans(ctx, received, []telemetry.Span{failingSpan(1)}); err != nil {
		t.Fatal(err)
	}
	group := func() investigation.FailureGroup {
		t.Helper()
		result, err := store.FailureGroups(ctx, investigation.FailureFilter{Limit: 10, GroupState: investigation.GroupAll}, nil)
		if err != nil || len(result.Items) != 1 {
			t.Fatalf("groups = %+v, %v", result.Items, err)
		}
		return result.Items[0]
	}
	key := group().Key
	for _, issue := range []string{"javascript:alert(1)", "/relative", "https://user:pass@jira.example.com/X-1"} {
		if err := store.SetGroupNote(ctx, key, "", issue, "", received); err == nil {
			t.Fatalf("accepted issue link %q", issue)
		}
	}
	if err := store.SetGroupNote(ctx, key, strings.Repeat("x", investigation.MaxGroupNote+1), "", "", received); err == nil {
		t.Fatal("accepted an oversized note")
	}
	noted := received.Add(time.Minute)
	if err := store.SetGroupNote(ctx, key, "Gateway timeout, see runbook", "https://jira.example.com/browse/PAY-12", "qa", noted); err != nil {
		t.Fatal(err)
	}
	if got := group(); got.Note != "Gateway timeout, see runbook" || got.IssueURL != "https://jira.example.com/browse/PAY-12" ||
		got.NoteBy != "qa" || got.NoteChanged == nil || !got.NoteChanged.Equal(noted) || got.State != investigation.GroupOpen {
		t.Fatalf("noted group = %+v", got)
	}
	if err := store.Prune(ctx, received); err != nil {
		t.Fatal(err)
	}
	if got := group(); got.Note == "" {
		t.Fatal("a note newer than the cutoff expired")
	}
	if err := store.SetGroupNote(ctx, key, "", "", "qa", noted); err != nil {
		t.Fatal(err)
	}
	if got := group(); got.Note != "" || got.IssueURL != "" || got.NoteChanged != nil {
		t.Fatalf("cleared group = %+v", got)
	}
}

// Triage belongs to a group for as long as it keeps failing, however long ago
// someone set it, and is forgotten once the group has been quiet.
func TestTriageOutlivesRetentionWhileGroupIsActive(t *testing.T) {
	ctx := t.Context()
	const retention = 7 * 24 * time.Hour
	start := time.Unix(1_700_000_000, 0).UTC()
	for _, state := range []investigation.GroupState{investigation.GroupMuted, investigation.GroupResolved} {
		t.Run(string(state), func(t *testing.T) {
			store, err := Open(ctx, filepath.Join(t.TempDir(), "active.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.WriteSpans(ctx, start, []telemetry.Span{failingSpan(1)}); err != nil {
				t.Fatal(err)
			}
			groups := func() []investigation.FailureGroup {
				t.Helper()
				result, err := store.FailureGroups(ctx, investigation.FailureFilter{Limit: 10, GroupState: investigation.GroupAll}, nil)
				if err != nil {
					t.Fatal(err)
				}
				return result.Items
			}
			key := groups()[0].Key
			version, want := "", state
			if state == investigation.GroupResolved {
				version = "2.0.0" // Only this version reopens it; the test never sends it.
			}
			if err := store.SetGroupState(ctx, key, state, version, "qa", start); err != nil {
				t.Fatal(err)
			}
			if err := store.SetGroupNote(ctx, key, "Known issue", "", "qa", start); err != nil {
				t.Fatal(err)
			}

			// One failure every three days keeps the group active for a month.
			last := start
			for i := byte(2); i <= 12; i++ {
				last = last.Add(3 * 24 * time.Hour)
				if err := store.WriteSpans(ctx, last, []telemetry.Span{failingSpan(i)}); err != nil {
					t.Fatal(err)
				}
				if err := store.Prune(ctx, last.Add(-retention)); err != nil {
					t.Fatal(err)
				}
			}
			if got := groups(); len(got) != 1 || got[0].State != want || got[0].Note != "Known issue" || got[0].ChangedBy != "qa" {
				t.Fatalf("active group after a month = %+v", got)
			}

			// Quiet for the whole retention period: nothing of it is left.
			if err := store.Prune(ctx, last.Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := store.WriteSpans(ctx, last.Add(retention), []telemetry.Span{failingSpan(99)}); err != nil {
				t.Fatal(err)
			}
			if got := groups(); len(got) != 1 || got[0].State != investigation.GroupOpen || got[0].Note != "" {
				t.Fatalf("group after a quiet period = %+v", got)
			}
		})
	}
}

// triagedStore holds one muted and noted group last received at the time it
// returns; states reports how many states and notes remain.
func triagedStore(t *testing.T) (store *Store, received time.Time, states func() int) {
	t.Helper()
	store, err := Open(t.Context(), filepath.Join(t.TempDir(), "triaged.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	start := time.Unix(1_700_000_000, 0).UTC()
	received = start.Add(6 * 24 * time.Hour)
	for i, at := range []time.Time{start, received} {
		if err := store.WriteSpans(t.Context(), at, []telemetry.Span{failingSpan(byte(i + 1))}); err != nil {
			t.Fatal(err)
		}
	}
	groups, err := store.FailureGroups(t.Context(), investigation.FailureFilter{Limit: 1}, nil)
	if err != nil || len(groups.Items) != 1 {
		t.Fatalf("groups = %+v, %v", groups, err)
	}
	key := groups.Items[0].Key
	if err := store.SetGroupState(t.Context(), key, investigation.GroupMuted, "", "", start); err != nil {
		t.Fatal(err)
	}
	if err := store.SetGroupNote(t.Context(), key, "Known issue", "", "", start); err != nil {
		t.Fatal(err)
	}
	return store, received, func() (count int) {
		t.Helper()
		if err := store.read.QueryRowContext(t.Context(), "SELECT (SELECT count(*) FROM group_states)+(SELECT count(*) FROM group_notes)").Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
}

// A full database evicts traces well before retention would.
func TestTriageOutlivesEvictedTraces(t *testing.T) {
	store, received, states := triagedStore(t)
	if err := store.Prune(t.Context(), received.Add(-7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), "DELETE FROM traces"); err != nil {
		t.Fatal(err)
	}
	if err := store.Prune(t.Context(), received.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := states(); got != 2 {
		t.Fatalf("%d of 2 kept for a group received within retention", got)
	}
	if err := store.Prune(t.Context(), received.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := states(); got != 0 {
		t.Fatalf("%d kept for a group quiet for the whole retention period", got)
	}
}

func TestTriageOutlivesRetentionOfPinnedTrace(t *testing.T) {
	store, received, states := triagedStore(t)
	if err := store.SetTracePin(t.Context(), telemetry.TraceID{1}, true, "", received); err != nil {
		t.Fatal(err)
	}
	if err := store.Prune(t.Context(), received.Add(30*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := states(); got != 2 {
		t.Fatalf("%d of 2 kept while a pinned trace still shows the group", got)
	}
}
