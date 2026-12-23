package notify

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/storage/sqlite"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

// flakyWebhook answers with the status reply returns for a body, and keeps
// the bodies it accepted. Checks send synchronously, so it needs no lock.
type flakyWebhook struct {
	url       string
	reply     func(body string) int
	attempts  int
	delivered []string
}

func newFlakyWebhook(t *testing.T, status int) *flakyWebhook {
	t.Helper()
	hook := &flakyWebhook{}
	hook.answer(status)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		hook.attempts++
		status := hook.reply(string(body))
		if status == http.StatusOK {
			hook.delivered = append(hook.delivered, string(body))
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	hook.url = server.URL
	return hook
}

func (h *flakyWebhook) answer(status int) { h.reply = func(string) int { return status } }

func (h *flakyWebhook) count(text string) int {
	count := 0
	for _, body := range h.delivered {
		if strings.Contains(body, text) {
			count++
		}
	}
	return count
}

func retryStore(t *testing.T) *sqlite.Store {
	t.Helper()
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "retry.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

// checkEvery runs checks at the server's interval in (from, to].
func checkEvery(t *testing.T, n *Notifier, from, to time.Time) {
	t.Helper()
	for now := from.Add(30 * time.Second); !now.After(to); now = now.Add(30 * time.Second) {
		_ = n.Check(t.Context(), now)
	}
}

func TestFailedNotificationIsRetriedOnce(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusServiceUnavailable)
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", store, start)
	record(t, store, 1, "POST /pay", start.Add(time.Second))
	if err := n.Check(t.Context(), start.Add(30*time.Second)); err == nil {
		t.Fatal("a failed delivery reported no error")
	}
	hook.answer(http.StatusOK)
	// The group receives nothing more, so only the retry can announce it.
	checkEvery(t, n, start.Add(30*time.Second), start.Add(time.Hour))
	if hook.count("POST /pay") != 1 {
		t.Fatalf("delivered = %q", hook.delivered)
	}
}

func TestFailedReopenedNotificationIsRetried(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusOK)
	start := time.Now().UTC().Truncate(time.Second)
	record(t, store, 1, "POST /pay", start.Add(-time.Hour))
	resolve(t, store, "POST /pay", investigation.GroupResolved, start.Add(-time.Minute))
	n := New(hook.url, JSON, "", store, start)
	record(t, store, 2, "POST /pay", start.Add(time.Second))
	hook.answer(http.StatusServiceUnavailable)
	checkEvery(t, n, start, start.Add(5*time.Minute))
	hook.answer(http.StatusOK)
	checkEvery(t, n, start.Add(5*time.Minute), start.Add(time.Hour))
	if hook.count("reopened_group") != 1 || len(hook.delivered) != 1 {
		t.Fatalf("delivered = %q", hook.delivered)
	}
}

func TestGroupMutedDuringOutageIsNotSent(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusServiceUnavailable)
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", store, start)
	record(t, store, 1, "POST /pay", start.Add(time.Second))
	record(t, store, 2, "POST /refund", start.Add(time.Second))
	checkEvery(t, n, start, start.Add(time.Minute))
	resolve(t, store, "POST /pay", investigation.GroupMuted, start.Add(time.Minute))
	hook.answer(http.StatusOK)
	checkEvery(t, n, start.Add(time.Minute), start.Add(time.Hour))
	if hook.count("POST /pay") != 0 || hook.count("POST /refund") != 1 {
		t.Fatalf("delivered = %q", hook.delivered)
	}
}

func resolve(t *testing.T, store *sqlite.Store, operation string, state investigation.GroupState, at time.Time) {
	t.Helper()
	groups, err := store.FailureGroups(t.Context(), investigation.FailureFilter{Limit: 1, Search: operation}, nil)
	if err != nil || len(groups.Items) != 1 {
		t.Fatalf("groups = %+v, %v", groups, err)
	}
	if err := store.SetGroupState(t.Context(), groups.Items[0].Key, state, "", "", at); err != nil {
		t.Fatal(err)
	}
}

func TestOutageOfOneWebhookDoesNotRepeatOrDelayAnother(t *testing.T) {
	store := retryStore(t)
	down, healthy := newFlakyWebhook(t, http.StatusServiceUnavailable), newFlakyWebhook(t, http.StatusOK)
	start := time.Now().UTC().Truncate(time.Second)
	n := New(down.url, JSON, "", store, start).WithApplications(map[string]Webhook{"Storefront": {healthy.url, JSON}})
	storefront := func(trace byte, operation string, at time.Time) {
		t.Helper()
		if err := store.WriteSpans(t.Context(), at, []telemetry.Span{{
			TraceID: telemetry.TraceID{trace}, ID: telemetry.SpanID{1}, Kind: telemetry.KindServer,
			ServiceName: "web", Name: operation, StatusCode: telemetry.StatusError, StartTime: at, EndTime: at.Add(time.Millisecond),
			ResourceAttributes: telemetry.Attributes{"service.namespace": "Storefront"},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	record(t, store, 1, "POST /pay", start.Add(time.Second))
	storefront(2, "GET /cart", start.Add(time.Second))
	checkEvery(t, n, start, start.Add(30*time.Minute))
	if len(healthy.delivered) != 1 {
		t.Fatalf("healthy webhook during the outage = %q", healthy.delivered)
	}
	storefront(3, "GET /search", start.Add(30*time.Minute+time.Second))
	checkEvery(t, n, start.Add(30*time.Minute), start.Add(30*time.Minute+30*time.Second))
	if healthy.count("GET /search") != 1 {
		t.Fatalf("a healthy webhook waited for the failing one: %q", healthy.delivered)
	}
	down.answer(http.StatusOK)
	checkEvery(t, n, start.Add(31*time.Minute), start.Add(90*time.Minute))
	if down.count("POST /pay") != 1 || len(down.delivered) != 1 || len(healthy.delivered) != 2 {
		t.Fatalf("after recovery: shared %q, application %q", down.delivered, healthy.delivered)
	}
}

func TestRetryResumesAfterDeliveredMessages(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusOK)
	hook.reply = func(string) int {
		if hook.attempts > 2 {
			return http.StatusBadGateway
		}
		return http.StatusOK
	}
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", store, start)
	operations := []string{"GET /a", "GET /b", "GET /c", "GET /d"}
	for i, operation := range operations {
		record(t, store, byte(i+1), operation, start.Add(time.Second))
	}
	checkEvery(t, n, start, start.Add(30*time.Second))
	if len(hook.delivered) != 2 || hook.attempts != 3 {
		t.Fatalf("first check: %d attempts, delivered %q", hook.attempts, hook.delivered)
	}
	hook.answer(http.StatusOK)
	checkEvery(t, n, start.Add(30*time.Second), start.Add(time.Hour))
	for _, operation := range operations {
		if hook.count(operation) != 1 {
			t.Errorf("%s delivered %d times", operation, hook.count(operation))
		}
	}
}

func TestRetriesBackOffAndExpire(t *testing.T) {
	store := retryStore(t)
	counter := &fullCounter{Store: store}
	hook := newFlakyWebhook(t, http.StatusServiceUnavailable)
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", counter, start)
	record(t, store, 1, "POST /pay", start.Add(time.Second))
	checkEvery(t, n, start, start.Add(2*time.Hour))
	// 240 checks ran; grouping every stored failure is what makes one costly.
	if hook.attempts < 5 || hook.attempts > 20 || counter.full > 20 {
		t.Fatalf("%d attempts and %d full checks in two hours", hook.attempts, counter.full)
	}
	checkEvery(t, n, start.Add(2*time.Hour), start.Add(25*time.Hour))
	hook.answer(http.StatusOK)
	attempts := hook.attempts
	checkEvery(t, n, start.Add(25*time.Hour), start.Add(26*time.Hour))
	if hook.attempts != attempts {
		t.Fatalf("a day-old notification was sent: %q", hook.delivered)
	}
}

func TestRejectedMessageDoesNotBlockLaterOnes(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusOK)
	hook.reply = func(body string) int {
		if strings.Contains(body, "GET /bad") {
			return http.StatusBadRequest
		}
		return http.StatusOK
	}
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", store, start)
	record(t, store, 1, "GET /good", start.Add(time.Second))
	record(t, store, 2, "GET /bad", start.Add(2*time.Second)) // Newest is sent first.
	if err := n.Check(t.Context(), start.Add(30*time.Second)); err == nil {
		t.Fatal("a rejected message reported no error")
	}
	checkEvery(t, n, start.Add(30*time.Second), start.Add(time.Hour))
	if hook.count("GET /good") != 1 || hook.attempts != 2 {
		t.Fatalf("%d attempts, delivered %q", hook.attempts, hook.delivered)
	}
}

// failOnce fails the first query that groups every stored failure.
type failOnce struct {
	*sqlite.Store
	failed bool
}

func (s *failOnce) FailureGroups(ctx context.Context, f investigation.FailureFilter, after *investigation.GroupCursor) (investigation.FailureGroups, error) {
	if f.From == nil && !s.failed {
		s.failed = true
		return investigation.FailureGroups{}, errors.New("database is busy")
	}
	return s.Store.FailureGroups(ctx, f, after)
}

func TestFailedQueryDoesNotLoseANewGroup(t *testing.T) {
	store := retryStore(t)
	hook := newFlakyWebhook(t, http.StatusOK)
	start := time.Now().UTC().Truncate(time.Second)
	n := New(hook.url, JSON, "", &failOnce{Store: store}, start)
	record(t, store, 1, "POST /pay", start.Add(time.Second))
	if err := n.Check(t.Context(), start.Add(30*time.Second)); err == nil {
		t.Fatal("a failed query reported no error")
	}
	checkEvery(t, n, start.Add(30*time.Second), start.Add(5*time.Minute))
	if hook.count("POST /pay") != 1 {
		t.Fatalf("delivered = %q", hook.delivered)
	}
}
