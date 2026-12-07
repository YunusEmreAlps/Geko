package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

// TestTailLatencyMeasurement is an opt-in diagnostic, not a performance gate.
// GEKO_TAIL_MEASURE_OUT receives per-export timings and percentiles. Run it in
// isolation, without other benchmarks. GEKO_TAIL_MEASURE_VARIANTS can select or
// reorder default,disabled (for example disabled,default for an order check).
//
// The manual single-request path matches writeSpanBatch without eviction. It
// separates begin/capacity, insertion (including SQL preparation), and commit;
// it excludes the FIFO, HTTP, and normalization. No checkpoint is forced during
// measurement. Only disposable test databases have autocheckpoint disabled.
// SQLite documents the default threshold and commit-thread checkpoint costs:
// https://www.sqlite.org/wal.html#performance_considerations
// https://www.sqlite.org/pragma.html#pragma_wal_autocheckpoint
func TestTailLatencyMeasurement(t *testing.T) {
	out := os.Getenv("GEKO_TAIL_MEASURE_OUT")
	if out == "" {
		t.Skip("set GEKO_TAIL_MEASURE_OUT to measure SQLite write stages")
	}
	const warmup, measured = 32, 512
	variants := []string{"default", "disabled"}
	if selected := os.Getenv("GEKO_TAIL_MEASURE_VARIANTS"); selected != "" {
		variants = strings.Split(selected, ",")
	}
	type sample struct {
		Export    int     `json:"export"`
		Warmup    bool    `json:"warmup"`
		BeginMS   float64 `json:"begin_capacity_ms"`
		InsertMS  float64 `json:"insert_ms"`
		CommitMS  float64 `json:"commit_ms"`
		TotalMS   float64 `json:"total_ms"`
		WALBefore int64   `json:"wal_bytes_before"`
		WALAfter  int64   `json:"wal_bytes_after"`
	}
	type result struct {
		Variant            string                        `json:"variant"`
		Autocheckpoint     int                           `json:"wal_autocheckpoint"`
		Synchronous        int                           `json:"synchronous"`
		PageSize           int                           `json:"page_size"`
		SQLite             string                        `json:"sqlite_version"`
		Summary            map[string]map[string]float64 `json:"summary_ms"`
		Samples            []sample                      `json:"samples"`
		Spans              int                           `json:"reopened_spans"`
		Traces             int                           `json:"reopened_traces"`
		DuplicateUnchanged bool                          `json:"duplicate_export_unchanged"`
	}
	results := make([]result, 0, len(variants))
	exports := make([][]telemetry.Span, warmup+measured)
	for i := range exports {
		exports[i] = concurrentIngestExport(i, len(exports))
	}
	for run, variant := range variants {
		if variant != "default" && variant != "disabled" {
			t.Fatalf("unknown variant %q", variant)
		}
		path := filepath.Join(t.TempDir(), fmt.Sprintf("tail-%d.db", run))
		store, err := Open(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		ctx := store.captureCapacity(t.Context())
		r := result{Variant: variant, Samples: make([]sample, 0, len(exports))}
		if variant == "disabled" {
			if _, err := store.db.ExecContext(ctx, "PRAGMA wal_autocheckpoint = 0"); err != nil {
				t.Fatal(err)
			}
		}
		for query, dest := range map[string]any{
			"PRAGMA wal_autocheckpoint": &r.Autocheckpoint,
			"PRAGMA synchronous":        &r.Synchronous,
			"PRAGMA page_size":          &r.PageSize,
			"SELECT sqlite_version()":   &r.SQLite,
		} {
			if err := store.db.QueryRowContext(ctx, query).Scan(dest); err != nil {
				t.Fatal(err)
			}
		}
		if (variant == "default" && r.Autocheckpoint != 1000) || (variant == "disabled" && r.Autocheckpoint != 0) {
			t.Fatalf("unexpected autocheckpoint %d for %s", r.Autocheckpoint, variant)
		}
		if len(results) > 0 && r.Synchronous != results[0].Synchronous {
			t.Fatalf("synchronous changed between variants: %d versus %d", r.Synchronous, results[0].Synchronous)
		}
		for export, spans := range exports {
			x := sample{Export: export, Warmup: export < warmup, WALBefore: tailWALSize(t, path)}
			begin, insert, commit, err := tailWriteStages(ctx, store, spans)
			if err != nil {
				t.Fatalf("%s export %d: %v", variant, export, err)
			}
			x.BeginMS, x.InsertMS, x.CommitMS = tailMillis(begin), tailMillis(insert), tailMillis(commit)
			x.TotalMS = tailMillis(begin + insert + commit)
			x.WALAfter = tailWALSize(t, path)
			r.Samples = append(r.Samples, x)
		}
		r.Summary = make(map[string]map[string]float64)
		for name, field := range map[string]func(sample) float64{
			"begin_capacity": func(x sample) float64 { return x.BeginMS },
			"insert":         func(x sample) float64 { return x.InsertMS },
			"commit":         func(x sample) float64 { return x.CommitMS },
			"total":          func(x sample) float64 { return x.TotalMS },
		} {
			values := make([]float64, 0, measured)
			for _, x := range r.Samples[warmup:] {
				values = append(values, field(x))
			}
			slices.Sort(values)
			r.Summary[name] = map[string]float64{"p50": values[(measured-1)/2], "p95": values[(measured*95+99)/100-1], "p99": values[(measured*99+99)/100-1], "max": values[measured-1]}
		}
		// Outside timing, resend one fixture to check duplicate handling, then
		// close and reopen to verify the committed rows survive reconnection.
		if _, _, _, err := tailWriteStages(ctx, store, exports[0]); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		reopened, err := Open(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		var projected int
		err = reopened.read.QueryRowContext(t.Context(), "SELECT (SELECT count(*) FROM spans),(SELECT count(*) FROM traces),(SELECT sum(span_count) FROM trace_services)").Scan(&r.Spans, &r.Traces, &projected)
		if err != nil {
			t.Fatal(err)
		}
		if r.Spans != len(exports)*128 || r.Traces != len(exports)*64 || projected != r.Spans {
			t.Fatalf("reopened counts spans=%d traces=%d projected=%d", r.Spans, r.Traces, projected)
		}
		if _, err := reopened.Check(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
		r.DuplicateUnchanged = true
		t.Logf("%s synchronous=%d autocheckpoint=%d summary=%v", variant, r.Synchronous, r.Autocheckpoint, r.Summary)
		results = append(results, r)
	}
	data, err := json.MarshalIndent(map[string]any{
		"goos": runtime.GOOS, "goarch": runtime.GOARCH, "go_version": runtime.Version(), "gomaxprocs": runtime.GOMAXPROCS(0),
		"warmup_exports": warmup, "measured_exports": measured, "spans_per_export": 128, "traces_per_export": 64,
		"interpretation": "Stage timings identify where elapsed time occurs. WAL size decreases indicate reuse/truncation only; they do not directly observe a checkpoint. Autocheckpoint disabled is diagnostic only, with synchronous unchanged. Reopen validates graceful-close persistence, not crash recovery.",
		"results":        results,
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func tailMillis(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

func tailWALSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path + "-wal")
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func tailWriteStages(ctx context.Context, store *Store, spans []telemetry.Span) (begin, insert, commit time.Duration, err error) {
	started := time.Now()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()
	if err = store.checkWriteCapacity(ctx, tx); err != nil {
		return 0, 0, 0, err
	}
	insertAt := time.Now()
	begin = insertAt.Sub(started)
	if err = insertSpanBatch(ctx, tx, time.Unix(1_800_000_000, 0).UnixNano(), spans); err != nil {
		return begin, 0, 0, err
	}
	commitAt := time.Now()
	insert = commitAt.Sub(insertAt)
	err = writeError(tx.Commit())
	commit = time.Since(commitAt)
	return
}
