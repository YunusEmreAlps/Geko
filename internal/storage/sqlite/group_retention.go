package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

// pruneTriage forgets the states and notes of groups that have no stored trace
// and were neither changed nor received since cutoff. It records when the
// others were last received, because a full database evicts traces before
// retention expires them.
func (s *Store) pruneTriage(ctx context.Context, cutoff time.Time) error {
	recorded, err := s.groupTimes(ctx, `SELECT group_key,min(active_ns) FROM
 (SELECT group_key,active_ns FROM group_states UNION ALL SELECT group_key,active_ns FROM group_notes) GROUP BY group_key`)
	if err != nil {
		return fmt.Errorf("read triaged groups: %w", err)
	}
	if len(recorded) == 0 {
		return nil
	}
	// Reading the totals first keeps this off the writer in the usual case,
	// where nothing was received or expired since the last run.
	matching, args, ok := summarizedGroupMatches(investigation.FailureFilter{})
	if !ok {
		return fmt.Errorf("group totals are unavailable")
	}
	received, err := s.groupTimes(ctx, `SELECT group_key,max(last_ns) FROM (`+matching+`)
 WHERE group_key IN (SELECT group_key FROM group_states UNION SELECT group_key FROM group_notes) GROUP BY group_key`, args...)
	if err != nil {
		return fmt.Errorf("read group activity: %w", err)
	}
	var expired []string
	for key, active := range recorded {
		last, stored := received[key]
		if stored && last <= active {
			delete(received, key)
		} else if !stored && active < cutoff.UnixNano() {
			expired = append(expired, key)
		}
	}
	if len(received) == 0 && len(expired) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("expire triage: %w", err)
	}
	defer tx.Rollback()
	var deleted int64
	for _, table := range []string{"group_states", "group_notes"} {
		for key, last := range received {
			if _, err := tx.ExecContext(ctx, "UPDATE "+table+" SET active_ns = ? WHERE group_key = ? AND active_ns < ?", last, key, last); err != nil {
				return fmt.Errorf("record activity in %s: %w", table, err)
			}
		}
		for _, key := range expired {
			// The state and note of one group can differ in age.
			result, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE group_key = ? AND active_ns < ?", key, cutoff.UnixNano())
			if err != nil {
				return fmt.Errorf("expire %s: %w", table, err)
			}
			count, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("count expired %s: %w", table, err)
			}
			deleted += count
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("expire triage: %w", err)
	}
	if deleted > 0 {
		s.revision.Add(1)
	}
	return nil
}

func (s *Store) groupTimes(ctx context.Context, query string, args ...any) (times map[string]int64, err error) {
	rows, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	times = make(map[string]int64)
	for rows.Next() {
		var key sql.NullString
		var ns int64
		if err := rows.Scan(&key, &ns); err != nil {
			return nil, err
		}
		if key.Valid {
			times[key.String] = ns
		}
	}
	return times, rows.Err()
}
