package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/YunusEmreAlps/geko/internal/ingest/otlp"
	"github.com/YunusEmreAlps/geko/internal/investigation"
)

const (
	evidenceFormat          = "geko.evidence/v1"
	evidenceManifestLimit   = 128 << 10
	evidenceReportLimit     = 64 << 10
	evidenceComparisonLimit = 5 << 20
	evidenceTotalLimit      = 64 << 20
	evidenceFileLimit       = reportLimit + 4
)

type evidenceFile struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type evidenceManifest struct {
	Format             string         `json:"format"`
	CreatedAt          time.Time      `json:"created_at"`
	CapturedAt         time.Time      `json:"captured_at"`
	RunID              string         `json:"run_id"`
	SnapshotStatus     string         `json:"snapshot_status"`
	ReportStatus       string         `json:"report_status"`
	ListedFailures     *int           `json:"listed_failures"`
	Truncated          bool           `json:"truncated"`
	ExportedTraces     int            `json:"exported_traces"`
	TraceRedaction     string         `json:"trace_redaction"`
	MetadataRedaction  string         `json:"metadata_redaction"`
	Coverage           string         `json:"coverage"`
	RunMembership      string         `json:"run_membership"`
	TestResults        string         `json:"test_results"`
	ComparisonIncluded bool           `json:"comparison_included"`
	TotalBytes         int64          `json:"total_bytes"`
	Files              []evidenceFile `json:"files"`
}

type evidenceArtifact struct {
	name string
	data []byte
}
type evidencePackage struct {
	manifest  evidenceManifest
	artifacts []evidenceArtifact
}

func evidenceCommand(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("use evidence preview, pack or inspect --from DIR")
	}
	mode := args[0]
	if mode != "preview" && mode != "pack" && mode != "inspect" {
		return errors.New("unknown evidence command")
	}
	flags := flag.NewFlagSet("evidence "+mode, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	from := flags.String("from", "", "completed run-report directory, or package for inspect")
	asJSON := flags.Bool("json", false, "print structured evidence metadata")
	var destination, redaction string
	if mode == "pack" {
		flags.StringVar(&destination, "out", "", "new output directory; existing paths are refused")
	}
	if mode != "inspect" {
		flags.StringVar(&redaction, "redaction", "strict", "trace redaction: strict or best_effort")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || *from == "" || mode == "pack" && destination == "" {
		return errors.New("provide --from DIR and, for pack, --out NEW_DIR")
	}
	if mode != "inspect" && redaction != "strict" && redaction != "best_effort" {
		return errors.New("trace redaction must be strict or best_effort")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var manifest evidenceManifest
	var err error
	if mode == "inspect" {
		manifest, err = inspectEvidence(ctx, *from)
	} else {
		if mode == "pack" {
			if _, statErr := os.Lstat(destination); !errors.Is(statErr, os.ErrNotExist) {
				return errors.New("evidence output must be a new directory")
			}
		}
		var pkg evidencePackage
		pkg, err = buildEvidence(ctx, *from, redaction, mode == "pack")
		if err == nil {
			manifest = pkg.manifest
			if mode == "pack" {
				err = writeEvidence(ctx, destination, pkg)
			}
		}
	}
	if err != nil {
		return err
	}
	result := struct {
		Mode              string           `json:"mode"`
		Manifest          evidenceManifest `json:"manifest"`
		IntegrityVerified bool             `json:"integrity_verified"`
		PrivacyVerified   bool             `json:"privacy_verified"`
	}{mode, manifest, mode == "inspect", false}
	if *asJSON {
		return json.NewEncoder(out).Encode(result)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Geko evidence %s\nRun: %s\nCaptured at: %s\nPackage timestamp: %s", mode, manifest.RunID, manifest.CapturedAt.UTC().Format(time.RFC3339Nano), manifest.CreatedAt.UTC().Format(time.RFC3339Nano))
	if mode == "preview" {
		text.WriteString(" (proposed; no package written)")
	}
	text.WriteByte('\n')
	if mode == "inspect" {
		text.WriteString("Integrity: verified (checksums, sizes and metadata)\n")
	} else {
		text.WriteString("Integrity: not verified (run inspect on the completed package)\n")
	}
	text.WriteString("Privacy: not verified\n")
	fmt.Fprintf(&text, "Report: %s; snapshot: %s\nListed failures: ", manifest.ReportStatus, manifest.SnapshotStatus)
	if manifest.ListedFailures == nil {
		text.WriteString("unknown\n")
	} else {
		fmt.Fprintf(&text, "%d\n", *manifest.ListedFailures)
	}
	truncated, comparison := "no", "not included"
	if manifest.Truncated {
		truncated = "yes"
	}
	if manifest.ComparisonIncluded {
		comparison = "included (captured; see comparison.json)"
	}
	fmt.Fprintf(&text, "Exported traces: %d\nTruncated: %s\nComparison: %s\nPayload bytes: %d\n", manifest.ExportedTraces, truncated, comparison, manifest.TotalBytes)
	text.WriteString("Run membership: declared by the source report\nTest assertions: not included\n")
	fmt.Fprintf(&text, "Trace redaction: %s; metadata: as captured\n", manifest.TraceRedaction)
	for _, file := range manifest.Files {
		fmt.Fprintf(&text, "  %s (%d bytes)\n", file.Path, file.Bytes)
	}
	text.WriteString("Retained observations only; missing failures do not prove a fix. Checksums do not authenticate authors or verify privacy. Review metadata before sharing.\n")
	_, err = io.WriteString(out, text.String())
	return err
}

func evidencePathLimit(name string) int64 {
	switch name {
	case "run.json":
		return maxRunSnapshotBytes
	case "report.json", "README.md":
		return evidenceReportLimit
	case "comparison.json":
		return evidenceComparisonLimit
	}
	if id, ok := strings.CutPrefix(name, "traces/"); ok {
		if id, ok = strings.CutSuffix(id, ".json"); ok && investigation.ValidRunID(id) {
			return otlp.TransferBytes
		}
	}
	return 0
}

func readEvidenceFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("evidence requires regular files, not symlinks or devices")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("evidence file exceeds its type or size limit")
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("evidence file exceeds size limit")
	}
	return data, nil
}

func evidenceJSON(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
