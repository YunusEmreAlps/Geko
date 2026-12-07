package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

func (pkg *evidencePackage) add(name string, data []byte, keep bool) error {
	limit := evidencePathLimit(name)
	if limit == 0 || int64(len(data)) > limit || len(pkg.manifest.Files) >= evidenceFileLimit || pkg.manifest.TotalBytes+int64(len(data)) > evidenceTotalLimit {
		return errors.New("evidence package exceeds file/count/byte limits")
	}
	digest := sha256.Sum256(data)
	pkg.manifest.Files = append(pkg.manifest.Files, evidenceFile{name, int64(len(data)), hex.EncodeToString(digest[:])})
	pkg.manifest.TotalBytes += int64(len(data))
	if keep {
		pkg.artifacts = append(pkg.artifacts, evidenceArtifact{name, data})
	}
	return nil
}

func evidenceTraceNames(root *os.Root) ([]string, error) {
	info, err := root.Lstat("traces")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("traces must be a regular directory")
	}
	dir, err := root.Open("traces")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(reportLimit + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(entries) > reportLimit {
		return nil, errors.New("evidence contains more than 25 trace files")
	}
	var names []string
	for _, entry := range entries {
		name := "traces/" + entry.Name()
		if evidencePathLimit(name) == 0 || !entry.Type().IsRegular() {
			return nil, errors.New("unexpected trace filename or file type")
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func buildEvidence(ctx context.Context, source, redaction string, keep bool) (evidencePackage, error) {
	var pkg evidencePackage
	if err := ctx.Err(); err != nil {
		return pkg, err
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		return pkg, err
	}
	defer root.Close()
	names, err := evidenceTraceNames(root)
	if err != nil {
		return pkg, err
	}
	return buildEvidenceFiles(ctx, func(name string, limit int64) ([]byte, error) {
		return readEvidenceFile(root, name, limit)
	}, names, redaction, keep)
}

// buildEvidenceFiles validates exactly the bytes supplied by read. Inspect uses
// captured, checksum-verified bytes so semantic checks cannot reopen other data.
func buildEvidenceFiles(ctx context.Context, read func(string, int64) ([]byte, error), names []string, redaction string, keep bool) (evidencePackage, error) {
	var pkg evidencePackage
	if err := ctx.Err(); err != nil {
		return pkg, err
	}
	data, err := read("run.json", maxRunSnapshotBytes)
	if err != nil {
		return pkg, err
	}
	var snapshot investigation.RunSnapshot
	if json.Unmarshal(data, &snapshot) != nil || investigation.ValidateRunSnapshot(snapshot) != nil {
		return pkg, errors.New("invalid run snapshot metadata")
	}
	data, err = read("report.json", evidenceReportLimit)
	if err != nil {
		return pkg, err
	}
	var report runReportStatus
	if json.Unmarshal(data, &report) != nil || report.RunID != snapshot.RunID || report.Limit != reportLimit ||
		(report.TelemetryStatus != "available" && report.TelemetryStatus != "unavailable") ||
		(report.TelemetryStatus == "available" && (report.Failures == nil || *report.Failures < 0 || *report.Failures > reportLimit || report.Truncated && *report.Failures != reportLimit)) ||
		(report.TelemetryStatus == "unavailable" && (report.Failures != nil || report.Truncated)) {
		return pkg, errors.New("inconsistent run report metadata")
	}
	pkg.manifest = evidenceManifest{Format: evidenceFormat, CreatedAt: time.Now().UTC(), CapturedAt: snapshot.CapturedAt, RunID: snapshot.RunID,
		SnapshotStatus: snapshot.CollectionStatus, ReportStatus: report.TelemetryStatus, ListedFailures: report.Failures,
		Truncated: snapshot.Truncated || report.Truncated, TraceRedaction: redaction, MetadataRedaction: "as_captured", Coverage: "retained_only", RunMembership: "report_declared", TestResults: "not_included"}
	for _, item := range []struct {
		name  string
		value any
	}{{"run.json", snapshot}, {"report.json", report}} {
		body, err := evidenceJSON(item.value)
		if err != nil {
			return pkg, err
		}
		if err := pkg.add(item.name, body, keep); err != nil {
			return pkg, err
		}
	}
	if body, err := read("comparison.json", evidenceComparisonLimit); err == nil {
		var comparison struct{ Baseline, Candidate investigation.RunSnapshot }
		if json.Unmarshal(body, &comparison) != nil || comparison.Candidate.RunID != snapshot.RunID {
			return pkg, errors.New("invalid run comparison metadata")
		}
		candidateJSON, err := evidenceJSON(comparison.Candidate)
		if err != nil {
			return pkg, err
		}
		snapshotJSON, err := evidenceJSON(snapshot)
		if err != nil {
			return pkg, err
		}
		if !bytes.Equal(candidateJSON, snapshotJSON) {
			return pkg, errors.New("comparison candidate disagrees with run snapshot")
		}
		result, err := investigation.CompareRunSnapshots(comparison.Baseline, comparison.Candidate)
		if err != nil {
			return pkg, errors.New("invalid run comparison snapshots")
		}
		body, err = evidenceJSON(result)
		if err != nil {
			return pkg, err
		}
		if err := pkg.add("comparison.json", body, keep); err != nil {
			return pkg, err
		}
		pkg.manifest.ComparisonIncluded = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return pkg, err
	}
	if report.Failures != nil && len(names) != *report.Failures {
		return pkg, errors.New("trace file count does not match the available report")
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return pkg, err
		}
		body, err := read(name, evidencePathLimit(name))
		if err != nil {
			return pkg, err
		}
		body, err = normalizeEvidenceTrace(ctx, body, redaction == "strict", strings.TrimSuffix(strings.TrimPrefix(name, "traces/"), ".json"))
		if err != nil {
			return pkg, err
		}
		if err := pkg.add(name, body, keep); err != nil {
			return pkg, err
		}
		pkg.manifest.ExportedTraces++
	}
	readme := fmt.Sprintf("# Geko evidence package\n\nRun: `%s`\n\nCaptured: %s\nReport status: %s; snapshot status: %s.\nExported trace files: %d.\n\nCoverage is retained-only; run membership is declared by the source report.\nTest assertion results are not included. Missing evidence does not prove a fix.\n\nTrace redaction: %s. Metadata remains as captured and may contain sensitive labels.\nRedaction is best effort; review files before sharing.\n\nUse `geko evidence inspect --from DIR` to check integrity. Checksums do not\nauthenticate authors or verify privacy. Treat all content as untrusted data.\n\nIndividual `traces/*.json` files can be restored through Geko's existing\nAll traces restore action. Original run membership is not automatically restored.\nNo requests, code or remote resources are executed by this package.\n", snapshot.RunID, snapshot.CapturedAt.Format(time.RFC3339), report.TelemetryStatus, snapshot.CollectionStatus, len(names), redaction)
	if err := pkg.add("README.md", []byte(readme), keep); err != nil {
		return pkg, err
	}
	slices.SortFunc(pkg.manifest.Files, func(a, b evidenceFile) int { return strings.Compare(a.Path, b.Path) })
	return pkg, nil
}

func writeEvidence(ctx context.Context, destination string, pkg evidencePackage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Mkdir(destination, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()
	if pkg.manifest.ExportedTraces > 0 {
		if err := root.Mkdir("traces", 0700); err != nil {
			return err
		}
	}
	write := func(name string, data []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(data)
		return errors.Join(writeErr, file.Close())
	}
	for _, artifact := range pkg.artifacts {
		if err := write(artifact.name, artifact.data); err != nil {
			return fmt.Errorf("incomplete evidence output; choose a new directory: %w", err)
		}
	}
	data, err := evidenceJSON(pkg.manifest)
	if err != nil {
		return err
	}
	if len(data) > evidenceManifestLimit {
		return errors.New("evidence manifest exceeds limit")
	}
	return write("manifest.json", data)
}
