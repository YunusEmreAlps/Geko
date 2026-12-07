package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/YunusEmreAlps/geko/internal/investigation"
)

func inspectEvidence(ctx context.Context, directory string) (evidenceManifest, error) {
	var manifest evidenceManifest
	if err := ctx.Err(); err != nil {
		return manifest, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return manifest, err
	}
	defer root.Close()
	data, err := readEvidenceFile(root, "manifest.json", evidenceManifestLimit)
	if err != nil {
		return manifest, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&manifest) != nil || manifest.Format != evidenceFormat || manifest.CreatedAt.IsZero() || len(manifest.Files) > evidenceFileLimit || !investigation.ValidRunID(manifest.RunID) ||
		(manifest.TraceRedaction != "strict" && manifest.TraceRedaction != "best_effort") || manifest.TotalBytes < 0 || manifest.TotalBytes > evidenceTotalLimit {
		return manifest, errors.New("invalid or unsupported evidence manifest")
	}
	if decoder.Decode(new(any)) != io.EOF {
		return manifest, errors.New("invalid trailing evidence manifest data")
	}
	seen := map[string]evidenceFile{}
	captured := map[string][]byte{}
	var traceNames []string
	var total int64
	for _, file := range manifest.Files {
		if err := ctx.Err(); err != nil {
			return manifest, err
		}
		limit := evidencePathLimit(file.Path)
		_, duplicate := seen[file.Path]
		digest, err := hex.DecodeString(file.SHA256)
		if limit == 0 || file.Bytes < 0 || file.Bytes > limit || len(digest) != sha256.Size || err != nil || strings.ToLower(file.SHA256) != file.SHA256 || duplicate {
			return manifest, errors.New("invalid evidence file entry")
		}
		body, err := readEvidenceFile(root, file.Path, limit)
		if err != nil {
			return manifest, err
		}
		actual := sha256.Sum256(body)
		if int64(len(body)) != file.Bytes || hex.EncodeToString(actual[:]) != file.SHA256 {
			return manifest, errors.New("evidence checksum or size mismatch")
		}
		seen[file.Path] = file
		captured[file.Path] = body
		if strings.HasPrefix(file.Path, "traces/") {
			traceNames = append(traceNames, file.Path)
		}
		total += file.Bytes
		if total > evidenceTotalLimit {
			return manifest, errors.New("evidence exceeds total byte limit")
		}
	}
	if total != manifest.TotalBytes {
		return manifest, errors.New("inconsistent evidence byte total")
	}
	if err := validateEvidenceEntries(root, seen); err != nil {
		return manifest, err
	}
	// Validate declared semantics independently of checksums. Report/README and
	// comparison metadata must match the canonical forms produced by this version.
	slices.Sort(traceNames)
	semantic, err := buildEvidenceFiles(ctx, func(name string, limit int64) ([]byte, error) {
		body, exists := captured[name]
		if !exists {
			return nil, os.ErrNotExist
		}
		if int64(len(body)) > limit {
			return nil, errors.New("evidence file exceeds limit")
		}
		return body, nil
	}, traceNames, manifest.TraceRedaction, false)
	if err != nil {
		return manifest, err
	}
	actual := semantic.manifest
	countsEqual := manifest.ListedFailures == nil && actual.ListedFailures == nil || manifest.ListedFailures != nil && actual.ListedFailures != nil && *manifest.ListedFailures == *actual.ListedFailures
	if manifest.RunID != actual.RunID || !manifest.CapturedAt.Equal(actual.CapturedAt) || manifest.ReportStatus != actual.ReportStatus || manifest.SnapshotStatus != actual.SnapshotStatus || manifest.Truncated != actual.Truncated || manifest.ExportedTraces != actual.ExportedTraces || manifest.ComparisonIncluded != actual.ComparisonIncluded || !countsEqual || manifest.MetadataRedaction != actual.MetadataRedaction || manifest.Coverage != actual.Coverage || manifest.RunMembership != actual.RunMembership || manifest.TestResults != actual.TestResults || len(manifest.Files) != len(actual.Files) {
		return manifest, errors.New("evidence manifest disagrees with captured metadata")
	}
	for _, file := range actual.Files {
		declared, exists := seen[file.Path]
		if !exists || !strings.HasPrefix(file.Path, "traces/") && (declared.SHA256 != file.SHA256 || declared.Bytes != file.Bytes) {
			return manifest, errors.New("evidence metadata is noncanonical or inconsistent")
		}
	}
	return manifest, nil
}

func validateEvidenceEntries(root *os.Root, files map[string]evidenceFile) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(evidenceFileLimit + 2)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if len(entries) > evidenceFileLimit+1 {
		return errors.New("unexpected evidence package entries")
	}
	traceCount := 0
	for name := range files {
		if strings.HasPrefix(name, "traces/") {
			traceCount++
		}
	}
	for _, entry := range entries {
		if entry.Name() == "traces" {
			if traceCount == 0 {
				return errors.New("undeclared evidence trace directory")
			}
			continue
		}
		_, declared := files[entry.Name()]
		if entry.Name() != "manifest.json" && !declared || !entry.Type().IsRegular() {
			return errors.New("unexpected evidence package file")
		}
	}
	names, err := evidenceTraceNames(root)
	if err != nil {
		return err
	}
	if len(names) != traceCount {
		return errors.New("undeclared evidence trace files")
	}
	for _, name := range names {
		if _, exists := files[name]; !exists {
			return errors.New("undeclared evidence trace file")
		}
	}
	return nil
}
