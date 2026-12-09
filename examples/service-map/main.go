// Command service-map exports one synthetic multi-service trace for UI exploration.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() (result error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, exporter.Shutdown(ctx)) }()
	start := time.Now().Add(-time.Second)
	var providers []*sdktrace.TracerProvider
	tracerFor := func(service string) trace.Tracer {
		// OTEL_RESOURCE_ATTRIBUTES, such as geko run's run ID, apply to every service.
		attributes, err := resource.Merge(resource.Environment(), resource.NewSchemaless(attribute.String("service.name", "demo-"+service)))
		if err != nil {
			attributes = resource.NewSchemaless(attribute.String("service.name", "demo-"+service))
		}
		provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(attributes))
		providers = append(providers, provider)
		return provider.Tracer("github.com/YunusEmreAlps/geko/synthetic-service-map")
	}
	frontend, checkout, catalog, payments, inventory := tracerFor("frontend"), tracerFor("checkout"), tracerFor("catalog"), tracerFor("payments"), tracerFor("inventory")
	rootCtx, root := frontend.Start(ctx, "POST /checkout", trace.WithSpanKind(trace.SpanKindServer), trace.WithTimestamp(start), trace.WithAttributes(attribute.Int("http.response.status_code", 500)))
	checkoutCtx, order := checkout.Start(rootCtx, "checkout.place", trace.WithSpanKind(trace.SpanKindServer), trace.WithTimestamp(start.Add(20*time.Millisecond)), trace.WithAttributes(attribute.Int("http.response.status_code", 500)))
	_, products := catalog.Start(checkoutCtx, "catalog.lookup", trace.WithSpanKind(trace.SpanKindServer), trace.WithTimestamp(start.Add(40*time.Millisecond)))
	products.End(trace.WithTimestamp(start.Add(110 * time.Millisecond)))
	_, stock := inventory.Start(checkoutCtx, "inventory.reserve", trace.WithSpanKind(trace.SpanKindServer), trace.WithTimestamp(start.Add(120*time.Millisecond)))
	stock.End(trace.WithTimestamp(start.Add(190 * time.Millisecond)))
	_, database := checkout.Start(checkoutCtx, "order.persist", trace.WithSpanKind(trace.SpanKindClient), trace.WithTimestamp(start.Add(130*time.Millisecond)), trace.WithAttributes(attribute.String("db.system.name", "postgresql")))
	database.End(trace.WithTimestamp(start.Add(160 * time.Millisecond)))
	_, cache := catalog.Start(checkoutCtx, "catalog.cache", trace.WithSpanKind(trace.SpanKindClient), trace.WithTimestamp(start.Add(165*time.Millisecond)), trace.WithAttributes(attribute.String("db.system", "redis")))
	cache.End(trace.WithTimestamp(start.Add(175 * time.Millisecond)))
	_, send := checkout.Start(checkoutCtx, "order.publish", trace.WithSpanKind(trace.SpanKindProducer), trace.WithTimestamp(start.Add(180*time.Millisecond)), trace.WithAttributes(attribute.String("messaging.system.name", "kafka"), attribute.String("messaging.operation.type", "send"), attribute.String("messaging.destination.name", "demo.orders")))
	send.End(trace.WithTimestamp(start.Add(195 * time.Millisecond)))
	_, process := inventory.Start(checkoutCtx, "order.process", trace.WithSpanKind(trace.SpanKindConsumer), trace.WithTimestamp(start.Add(205*time.Millisecond)), trace.WithLinks(trace.Link{SpanContext: send.SpanContext()}), trace.WithAttributes(attribute.String("messaging.system.name", "kafka"), attribute.String("messaging.operation.type", "process"), attribute.String("messaging.destination.name", "demo.orders")))
	process.End(trace.WithTimestamp(start.Add(225 * time.Millisecond)))
	_, unknown := checkout.Start(checkoutCtx, "unknown.client", trace.WithSpanKind(trace.SpanKindClient), trace.WithTimestamp(start.Add(230*time.Millisecond)))
	unknown.End(trace.WithTimestamp(start.Add(235 * time.Millisecond)))
	_, conflicting := checkout.Start(checkoutCtx, "conflicting.client", trace.WithSpanKind(trace.SpanKindClient), trace.WithTimestamp(start.Add(240*time.Millisecond)), trace.WithAttributes(attribute.String("db.system", "redis"), attribute.String("http.request.method", "GET")))
	conflicting.End(trace.WithTimestamp(start.Add(245 * time.Millisecond)))
	_, payment := payments.Start(checkoutCtx, "payment.authorize", trace.WithSpanKind(trace.SpanKindServer), trace.WithTimestamp(start.Add(200*time.Millisecond)))
	payment.RecordError(errors.New("synthetic demo: payment gateway timed out"), trace.WithTimestamp(start.Add(440*time.Millisecond)))
	payment.SetStatus(codes.Error, "synthetic payment timeout")
	payment.End(trace.WithTimestamp(start.Add(450 * time.Millisecond)))
	order.SetStatus(codes.Error, "checkout failed")
	order.End(trace.WithTimestamp(start.Add(470 * time.Millisecond)))
	root.SetStatus(codes.Error, "checkout failed")
	root.End(trace.WithTimestamp(start.Add(490 * time.Millisecond)))
	// Flush every service before shutting down the shared exporter.
	for _, provider := range providers {
		if err := provider.ForceFlush(ctx); err != nil {
			result = errors.Join(result, err)
		}
	}
	for _, provider := range providers {
		if err := provider.Shutdown(ctx); err != nil {
			result = errors.Join(result, err)
		}
	}
	if result == nil {
		fmt.Printf("Synthetic demo trace: %s\n", root.SpanContext().TraceID())
	}
	return result
}
