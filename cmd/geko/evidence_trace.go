package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/YunusEmreAlps/geko/internal/ingest/otlp"
	"github.com/YunusEmreAlps/geko/internal/investigation"
	"github.com/YunusEmreAlps/geko/internal/telemetry"
)

type evidenceSpans struct{ spans []telemetry.Span }

func (capture *evidenceSpans) WriteSpans(ctx context.Context, _ time.Time, spans []telemetry.Span) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	capture.spans = spans
	return nil
}

// Reuse the receiver's bounded wire validation/privacy path without a database,
// listener or credentials. Export again using the existing standalone format.
func normalizeEvidenceTrace(ctx context.Context, data []byte, strict bool, expected string) ([]byte, error) {
	capture := &evidenceSpans{}
	receiver := otlp.NewHandlerWithRedaction(capture, strict)
	id, err := receiver.RestoreTraceJSON(ctx, bytes.NewReader(data), func(context.Context, telemetry.TraceID) (bool, error) { return false, nil })
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(id[:]) != expected {
		return nil, errors.New("trace filename does not match its OTLP trace ID")
	}
	return otlp.EncodeTraceJSON(id, strict, func(visit func(investigation.Span) error) error {
		for _, span := range capture.spans {
			if err := ctx.Err(); err != nil {
				return err
			}
			parent := ""
			if span.ParentID != (telemetry.SpanID{}) {
				parent = hex.EncodeToString(span.ParentID[:])
			}
			view := investigation.Span{SpanSummary: investigation.SpanSummary{SpanID: hex.EncodeToString(span.ID[:]), Service: span.ServiceName, Operation: span.Name},
				OTel: span.OTel, ParentID: parent, Kind: span.Kind, Start: span.StartTime, End: span.EndTime, StatusCode: span.StatusCode, StatusDescription: span.StatusDescription,
				ResourceAttributes: span.ResourceAttributes, Scope: span.Scope, Attributes: span.Attributes, Events: span.Events}
			if err := visit(view); err != nil {
				return err
			}
		}
		return nil
	})
}
