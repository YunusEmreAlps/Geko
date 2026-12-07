package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

func comparisonEvidencePackage(t *testing.T, id string, unavailable bool) string {
	t.Helper()
	source := evidenceFixture(t)
	body, err := os.ReadFile(filepath.Join(source, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snapshot investigation.RunSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		t.Fatal(err)
	}
	snapshot.RunID = id
	n := 1
	report := runReportStatus{RunID: id, TelemetryStatus: "available", Failures: &n, Limit: reportLimit}
	if unavailable {
		snapshot = investigation.UnavailableRun(id)
		report.TelemetryStatus, report.Failures = "unavailable", nil
		if err := os.Remove(filepath.Join(source, "traces", "01000000000000000000000000000000.json")); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveRunSnapshotFile(source, snapshot); err != nil {
		t.Fatal(err)
	}
	if err := saveRunReportStatus(source, report); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "package")
	evidenceRun(t, "pack", "--from", source, "--out", destination, "--json")
	return destination
}

func TestCompareEvidencePackagesAndSnapshotFiles(t *testing.T) {
	left := comparisonEvidencePackage(t, strings.Repeat("a", 32), false)
	right := comparisonEvidencePackage(t, strings.Repeat("b", 32), false)
	t.Setenv("GEKO_CONFIG", filepath.Join(t.TempDir(), "missing.yaml"))
	for _, baseline := range []string{left, filepath.Join(left, "run.json")} {
		var out bytes.Buffer
		if err := run(t.Context(), []string{"compare-runs", "--baseline", baseline, "--candidate", right, "--json"}, &out); err != nil {
			t.Fatal(err)
		}
		var result investigation.RunComparison
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Status != "partial" || len(result.Groups) != 1 || result.Groups[0].State != "recurring" {
			t.Fatalf("comparison: %s (%v)", &out, err)
		}
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"compare-runs", "--baseline", left, "--candidate", right}, &out); err != nil || !strings.Contains(out.String(), "partial") {
		t.Fatalf("text comparison: %s %v", &out, err)
	}
}

func TestCompareEvidenceRejectsTamperedArtifacts(t *testing.T) {
	for _, name := range []string{"README.md", "traces/01000000000000000000000000000000.json"} {
		for _, side := range []string{"baseline", "candidate"} {
			t.Run(side+"/"+name, func(t *testing.T) {
				left := comparisonEvidencePackage(t, strings.Repeat("a", 32), false)
				right := comparisonEvidencePackage(t, strings.Repeat("b", 32), false)
				bad := left
				if side == "candidate" {
					bad = right
				}
				if err := os.WriteFile(filepath.Join(bad, name), []byte("modified"), 0600); err != nil {
					t.Fatal(err)
				}
				var out bytes.Buffer
				if err := run(t.Context(), []string{"compare-runs", "--baseline", left, "--candidate", right, "--json"}, &out); err == nil || out.Len() != 0 {
					t.Fatalf("tampered %s accepted: %s %v", side, &out, err)
				}
			})
		}
	}
}

func TestCompareEvidenceUnavailableAndInvalidSources(t *testing.T) {
	left := comparisonEvidencePackage(t, strings.Repeat("a", 32), false)
	right := comparisonEvidencePackage(t, strings.Repeat("b", 32), true)
	var out bytes.Buffer
	if err := run(t.Context(), []string{"compare-runs", "--baseline", left, "--candidate", right}, &out); err != nil || !strings.Contains(out.String(), "trace count unknown") {
		t.Fatalf("unknown lost: %s %v", &out, err)
	}
	for _, candidate := range []string{left, t.TempDir()} {
		out.Reset()
		if err := run(t.Context(), []string{"compare-runs", "--baseline", left, "--candidate", candidate, "--json"}, &out); err == nil || out.Len() != 0 {
			t.Fatalf("invalid source accepted: %s %v", &out, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := loadRunSnapshot(ctx, left, "", "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
