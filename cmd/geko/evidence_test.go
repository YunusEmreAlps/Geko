package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YunusEmreAlps/geko/internal/ingest/otlp"
	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/storage/sqlite"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

type evidenceTestResult struct {
	Mode     string `json:"mode"`
	Manifest struct {
		RunID          string `json:"run_id"`
		TraceRedaction string `json:"trace_redaction"`
		ReportStatus   string `json:"report_status"`
		ListedFailures *int   `json:"listed_failures"`
		ExportedTraces int    `json:"exported_traces"`
		Files          []struct {
			Path   string `json:"path"`
			SHA256 string `json:"sha256"`
		} `json:"files"`
	} `json:"manifest"`
	IntegrityVerified bool `json:"integrity_verified"`
	PrivacyVerified   bool `json:"privacy_verified"`
}

func evidenceFixture(t *testing.T) string {
	t.Helper()
	source := t.TempDir()
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	id := telemetry.TraceID{1}
	now := time.Now().UTC()
	const runID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	span := telemetry.Span{TraceID: id, ID: telemetry.SpanID{1}, Kind: telemetry.KindServer, ServiceName: "api", Name: "POST /form",
		StartTime: now, EndTime: now.Add(time.Millisecond), StatusCode: telemetry.StatusError,
		ResourceAttributes: telemetry.Attributes{"geko.run.id": runID},
		Events:             []telemetry.Event{{Name: "exception", Time: now, Attributes: telemetry.Attributes{"exception.type": "ValidationError", "exception.message": "private-exception-message"}}}}
	if err := store.WriteSpans(t.Context(), now, []telemetry.Span{span}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.RunSnapshot(t.Context(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveRunSnapshotFile(source, snapshot); err != nil {
		t.Fatal(err)
	}
	n := 1
	if err := saveRunReportStatus(source, runReportStatus{RunID: runID, TelemetryStatus: "available", Failures: &n, Limit: reportLimit}); err != nil {
		t.Fatal(err)
	}
	body, err := otlp.EncodeTraceJSON(id, false, func(visit func(investigation.Span) error) error { return store.VisitTraceSpans(t.Context(), id, visit) })
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "traces"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "traces", hex.EncodeToString(id[:])+".json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"report.md", "geko.yaml", "credentials.env"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte("do-not-share <img src=https://example.invalid/track>"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return source
}

func evidenceRun(t *testing.T, args ...string) evidenceTestResult {
	t.Helper()
	var out bytes.Buffer
	if err := run(t.Context(), append([]string{"evidence"}, args...), &out); err != nil {
		t.Fatal(err)
	}
	var result evidenceTestResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("result %s: %v", out.String(), err)
	}
	return result
}

func TestEvidencePreviewPackInspectOffline(t *testing.T) {
	source := evidenceFixture(t)
	t.Setenv("GEKO_CONFIG", filepath.Join(t.TempDir(), "absent.yaml"))
	t.Setenv("GEKO_LISTEN_ADDR", "invalid")
	preview := evidenceRun(t, "preview", "--from", source, "--json")
	if preview.Mode != "preview" || preview.Manifest.ExportedTraces != 1 || preview.Manifest.TraceRedaction != "strict" || preview.IntegrityVerified || preview.PrivacyVerified {
		t.Fatalf("preview: %+v", preview)
	}
	destination := filepath.Join(t.TempDir(), "package")
	evidenceRun(t, "pack", "--from", source, "--out", destination, "--json")
	verified := evidenceRun(t, "inspect", "--from", destination, "--json")
	if !verified.IntegrityVerified || verified.PrivacyVerified || verified.Manifest.RunID != preview.Manifest.RunID {
		t.Fatalf("inspection: %+v", verified)
	}
	for _, file := range verified.Manifest.Files {
		if len(file.SHA256) != 64 {
			t.Fatalf("missing digest: %+v", file)
		}
		body, err := os.ReadFile(filepath.Join(destination, filepath.FromSlash(file.Path)))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(body, []byte("private-exception-message")) || bytes.Contains(body, []byte("do-not-share")) {
			t.Fatalf("excluded data copied to %s", file.Path)
		}
	}
	if _, err := os.Stat(filepath.Join(destination, "credentials.env")); !os.IsNotExist(err) {
		t.Fatal("unrelated source file copied")
	}
	if _, err := os.Stat(filepath.Join(source, "manifest.json")); !os.IsNotExist(err) {
		t.Fatal("preview/pack modified source")
	}
	body, err := os.ReadFile(filepath.Join(source, "traces", "01000000000000000000000000000000.json"))
	if err != nil || !bytes.Contains(body, []byte("private-exception-message")) {
		t.Fatal("source trace was rewritten")
	}
}

func TestEvidencePreservesUnknownReportCounts(t *testing.T) {
	source := evidenceFixture(t)
	if err := saveRunReportStatus(source, runReportStatus{RunID: strings.Repeat("a", 32), TelemetryStatus: "unavailable", Limit: reportLimit}); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "package")
	result := evidenceRun(t, "pack", "--from", source, "--out", destination, "--json")
	if result.Manifest.ReportStatus != "unavailable" || result.Manifest.ListedFailures != nil || result.Manifest.ExportedTraces != 1 {
		t.Fatalf("unknown count became zero: %+v", result)
	}
	evidenceRun(t, "inspect", "--from", destination, "--json")
}

func TestEvidenceRejectsExistingOutputAndMismatchedReports(t *testing.T) {
	source := evidenceFixture(t)
	destination := t.TempDir()
	keep := filepath.Join(destination, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "pack", "--from", source, "--out", destination}, &out); err == nil {
		t.Fatal("existing destination replaced")
	}
	if body, _ := os.ReadFile(keep); string(body) != "keep" {
		t.Fatal("existing data changed")
	}
	n := 1
	if err := saveRunReportStatus(source, runReportStatus{RunID: strings.Repeat("b", 32), TelemetryStatus: "available", Failures: &n, Limit: reportLimit}); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("mismatched run IDs accepted")
	}
}

func TestEvidenceDetectsModifiedFilesAndUnsafeManifestPaths(t *testing.T) {
	source := evidenceFixture(t)
	destination := filepath.Join(t.TempDir(), "package")
	evidenceRun(t, "pack", "--from", source, "--out", destination, "--json")
	manifestPath := filepath.Join(destination, "manifest.json")
	original, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(destination, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(destination, "README.md"), []byte("modified"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "inspect", "--from", destination}, &out); err == nil {
		t.Fatal("modified file accepted")
	}
	if err := os.WriteFile(filepath.Join(destination, "README.md"), readme, 0600); err != nil {
		t.Fatal(err)
	}
	unsafe := bytes.Replace(original, []byte(`"path": "run.json"`), []byte(`"path": "../run.json"`), 1)
	if bytes.Equal(unsafe, original) {
		t.Fatal("manifest fixture has no run.json")
	}
	if err := os.WriteFile(manifestPath, unsafe, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"evidence", "inspect", "--from", destination}, &out); err == nil {
		t.Fatal("unsafe manifest path accepted")
	}
}

func TestEvidenceRejectsWrongTraceAndOversizedMetadata(t *testing.T) {
	source := evidenceFixture(t)
	trace := filepath.Join(source, "traces", "01000000000000000000000000000000.json")
	if err := os.Rename(trace, filepath.Join(source, "traces", strings.Repeat("b", 32)+".json")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("trace filename mismatch accepted")
	}
	source = evidenceFixture(t)
	body, err := os.ReadFile(filepath.Join(source, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	body = append(bytes.TrimSpace(body)[:len(bytes.TrimSpace(body))-1], []byte(`,"ignored":"`+strings.Repeat("x", 2<<20)+`"}`)...)
	if err := os.WriteFile(filepath.Join(source, "run.json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("oversized snapshot accepted")
	}
}

func TestEvidenceIncludesRecomputedComparisonAndExplicitRelaxedPolicy(t *testing.T) {
	source := evidenceFixture(t)
	body, err := os.ReadFile(filepath.Join(source, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var candidate investigation.RunSnapshot
	if err := json.Unmarshal(body, &candidate); err != nil {
		t.Fatal(err)
	}
	baseline := candidate
	baseline.RunID = strings.Repeat("b", 32)
	baseline.CapturedAt = baseline.CapturedAt.Add(-time.Minute)
	body, err = json.Marshal(map[string]any{"baseline": baseline, "candidate": candidate, "status": "verified-fix", "groups": []any{map[string]any{"text": "do-not-share"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "comparison.json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "package")
	result := evidenceRun(t, "pack", "--from", source, "--out", destination, "--redaction", "best_effort", "--json")
	if result.Manifest.TraceRedaction != "best_effort" {
		t.Fatal("explicit policy not recorded")
	}
	evidenceRun(t, "inspect", "--from", destination, "--json")
	body, err = os.ReadFile(filepath.Join(destination, "comparison.json"))
	if err != nil {
		t.Fatal(err)
	}
	var compared investigation.RunComparison
	if err := json.Unmarshal(body, &compared); err != nil || compared.Status != "partial" || len(compared.Groups) != 1 || compared.Groups[0].State != "recurring" {
		t.Fatalf("comparison was not recomputed: %s %v", body, err)
	}
	if bytes.Contains(body, []byte("verified-fix")) || bytes.Contains(body, []byte("do-not-share")) {
		t.Fatal("untrusted comparison claims copied")
	}
	body, err = os.ReadFile(filepath.Join(destination, "traces", "01000000000000000000000000000000.json"))
	if err != nil || !bytes.Contains(body, []byte("private-exception-message")) {
		t.Fatal("explicit best-effort policy did not retain the permitted message")
	}
}

func TestEvidenceRejectsUndeclaredPackageFilesAndOversizedTrace(t *testing.T) {
	source := evidenceFixture(t)
	destination := filepath.Join(t.TempDir(), "package")
	evidenceRun(t, "pack", "--from", source, "--out", destination, "--json")
	if err := os.WriteFile(filepath.Join(destination, "credentials.env"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "inspect", "--from", destination}, &out); err == nil {
		t.Fatal("undeclared package file accepted")
	}
	path := filepath.Join(source, "traces", "01000000000000000000000000000000.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body = append(body, bytes.Repeat([]byte(" "), 4<<20)...)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("oversized valid trace accepted")
	}
}

func TestEvidenceRejectsSymlinkedTraceDirectory(t *testing.T) {
	source := evidenceFixture(t)
	outside := filepath.Join(t.TempDir(), "traces")
	if err := os.Rename(filepath.Join(source, "traces"), outside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(source, "traces")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("symlinked trace directory accepted")
	}
}

func TestEvidenceRejectsSymlinkedMetadata(t *testing.T) {
	source := evidenceFixture(t)
	path := filepath.Join(source, "run.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "run.json")
	if err := os.WriteFile(outside, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("symlinked metadata accepted")
	}
}

func TestEvidenceCancellationDoesNotCreateOutput(t *testing.T) {
	source := evidenceFixture(t)
	destination := filepath.Join(t.TempDir(), "package")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	err := run(ctx, []string{"evidence", "pack", "--from", source, "--out", destination}, &out)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatal("canceled pack created output")
	}
}

func TestEvidenceRejectsConflictingComparisonCandidate(t *testing.T) {
	source := evidenceFixture(t)
	body, err := os.ReadFile(filepath.Join(source, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var candidate investigation.RunSnapshot
	if err := json.Unmarshal(body, &candidate); err != nil {
		t.Fatal(err)
	}
	baseline := candidate
	baseline.RunID = strings.Repeat("b", 32)
	candidate.CapturedAt = candidate.CapturedAt.Add(time.Minute)
	body, err = json.Marshal(map[string]any{"baseline": baseline, "candidate": candidate})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "comparison.json"), body, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"evidence", "preview", "--from", source}, &out); err == nil {
		t.Fatal("conflicting comparison candidate accepted")
	}
}
