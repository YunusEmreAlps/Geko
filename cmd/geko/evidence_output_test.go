package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

func TestEvidenceTextSummaryDistinguishesVerificationAndCaptureScope(t *testing.T) {
	source := evidenceFixture(t)
	body, err := os.ReadFile(filepath.Join(source, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snapshot investigation.RunSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		t.Fatal(err)
	}
	snapshot.Truncated = true
	if err := saveRunSnapshotFile(source, snapshot); err != nil {
		t.Fatal(err)
	}
	baseline := snapshot
	baseline.RunID = strings.Repeat("b", 32)
	comparison, err := investigation.CompareRunSnapshots(baseline, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	body, err = json.Marshal(comparison)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "comparison.json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "package")
	for _, mode := range []string{"preview", "pack", "inspect"} {
		args := []string{"evidence", mode, "--from", source}
		if mode == "pack" {
			args = append(args, "--out", destination)
		}
		if mode == "inspect" {
			args[3] = destination
		}
		var out bytes.Buffer
		if err := run(t.Context(), args, &out); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"Captured at: " + snapshot.CapturedAt.UTC().Format(time.RFC3339Nano),
			"Package timestamp: ", "Listed failures: 1", "Truncated: yes",
			"Comparison: included", "Privacy: not verified", "Payload bytes: ",
			"Run membership: declared by the source report", "Test assertions: not included",
		} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("%s missing %q: %s", mode, want, &out)
			}
		}
		want := "Integrity: not verified"
		if mode == "inspect" {
			want = "Integrity: verified"
		}
		if !strings.Contains(out.String(), want) {
			t.Fatalf("%s integrity: %s", mode, &out)
		}
	}
	if err := os.WriteFile(filepath.Join(destination, "README.md"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "inspect", "--from", destination}, &out); err == nil || out.Len() != 0 {
		t.Fatalf("failed inspection published a summary: %s %v", &out, err)
	}
}

func TestEvidenceTextSummaryKeepsUnknownDistinctFromZero(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		id := strings.Repeat("c", 32)
		source := t.TempDir()
		snapshot := comparisonSnapshot(id)
		n := 0
		report := runReportStatus{RunID: id, TelemetryStatus: "available", Failures: &n, Limit: reportLimit}
		if unknown {
			snapshot = investigation.UnavailableRun(id)
			report.TelemetryStatus, report.Failures = "unavailable", nil
		}
		if err := saveRunSnapshotFile(source, snapshot); err != nil {
			t.Fatal(err)
		}
		if err := saveRunReportStatus(source, report); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err != nil {
			t.Fatal(err)
		}
		want := "Listed failures: 0"
		if unknown {
			want = "Listed failures: unknown"
		}
		if !strings.Contains(out.String(), want) || !strings.Contains(out.String(), "Comparison: not included") || !strings.Contains(out.String(), "Truncated: no") {
			t.Fatalf("unknown=%t: %s", unknown, &out)
		}
	}
}
