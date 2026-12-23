package notify

import (
	"context"
	"errors"
	"net/http"
	"time"
)

const (
	// The first retry is due by the next check; later ones back off, because
	// each groups every stored failure.
	retryDelay    = 15 * time.Second
	maxRetryDelay = 15 * time.Minute
	// retryFor is how long an undelivered notification is worth sending.
	retryFor = 24 * time.Hour
)

// retry tracks a webhook that failed to receive a notification. Checks select
// its events again from the store, so a group muted meanwhile is not sent.
type retry struct {
	since    time.Time // Start of the window holding undelivered events.
	at       time.Time // When to try again.
	failures int
}

// waiting reports whether a webhook failed and its next attempt isn't due.
func (n *Notifier) waiting(target string, now time.Time) bool {
	retry, failed := n.retries[target]
	return failed && now.Before(retry.at)
}

func (n *Notifier) retryDue(now time.Time) bool {
	for _, retry := range n.retries {
		if !now.Before(retry.at) {
			return true
		}
	}
	return false
}

// windowFor extends window back to a failing webhook's undelivered events.
func (n *Notifier) windowFor(target string, now, window time.Time) time.Time {
	retry, failed := n.retries[target]
	if !failed {
		return window
	}
	since := retry.since
	if oldest := now.Add(-retryFor); since.Before(oldest) {
		since = oldest
	}
	if since.Before(window) {
		return since
	}
	return window
}

// oldestWindow is the earliest window any webhook still needs.
func (n *Notifier) oldestWindow(now, window time.Time) time.Time {
	oldest := window
	for target := range n.retries {
		if since := n.windowFor(target, now, window); since.Before(oldest) {
			oldest = since
		}
	}
	return oldest
}

// postpone schedules the next attempt after a failure.
func (n *Notifier) postpone(target string, now, window time.Time) {
	next := retry{since: n.windowFor(target, now, window), failures: n.retries[target].failures + 1}
	next.at = now.Add(min(retryDelay<<min(next.failures-1, 6), maxRetryDelay))
	n.retries[target] = next
}

// deliver sends events to one webhook: at most maxMessages, then one summary
// of the rest. It stops at the first failure worth retrying and returns how
// many events, from the first, need no retry.
func (n *Notifier) deliver(ctx context.Context, webhook Webhook, events []event) (handled int, retry bool, err error) {
	for i, e := range events {
		last := i == maxMessages
		if last {
			e = n.summary(len(events)-maxMessages, n.ownApplication(e.Group.Application))
		} else {
			e.URL = n.groupURL(e.Group.Key)
		}
		if sendErr := n.send(ctx, webhook, e); sendErr != nil {
			err = errors.Join(err, sendErr)
			if !errors.As(sendErr, new(rejectedError)) {
				return i, true, err
			}
		}
		if last {
			break
		}
	}
	return len(events), false, err
}

// rejectedError is a response that sending the same message again won't
// change. Retrying it would hold back every later notification.
type rejectedError string

func (e rejectedError) Error() string { return string(e) }

func responseError(response *http.Response) error {
	switch code := response.StatusCode; {
	case code >= 200 && code <= 299:
		return nil
	case code >= 400 && code <= 499 && code != http.StatusRequestTimeout && code != http.StatusTooEarly && code != http.StatusTooManyRequests:
		return rejectedError(response.Status)
	}
	return errors.New(response.Status)
}
