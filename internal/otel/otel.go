// Package otel bootstraps the OpenTelemetry SDK for the CRM API.
//
// It creates and registers a global TracerProvider and MeterProvider that
// export via OTLP/HTTP to the collector endpoint defined by the OTEL_ENDPOINT
// environment variable (default: http://localhost:4318).
//
// Call Init at process startup and defer the returned shutdown function so that
// all in-flight spans and metrics are flushed before the process exits:
//
//	shutdown, err := otel.Init(ctx)
//	if err != nil { log.Fatal(err) }
//	defer shutdown(ctx)
//
// Every handler package can then obtain a tracer from the global provider:
//
//	tracer := otel.Tracer("crm-api")
//	ctx, span := tracer.Start(ctx, "operation-name")
//	defer span.End()
package otel

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	// ServiceName is the value used in the service.name resource attribute.
	// The OTel collector and desktop viewer both display this label.
	ServiceName = "crm-api"

	// defaultEndpoint is the OTLP/HTTP base URL used when OTEL_ENDPOINT is unset.
	defaultEndpoint = "localhost:4318"
)

// ShutdownFunc flushes and shuts down both the TracerProvider and the
// MeterProvider.  Call it via defer in main after a successful Init.
type ShutdownFunc func(ctx context.Context) error

// Init creates an OTLP/HTTP TracerProvider and MeterProvider, registers them
// as the global OTel providers, and returns a ShutdownFunc.
//
// The OTEL_ENDPOINT environment variable overrides the default collector
// address (localhost:4318).  Set it to host:port without a scheme — the SDK
// uses HTTP by default.
func Init(ctx context.Context) (ShutdownFunc, error) {
	endpoint := defaultEndpoint
	if ep := os.Getenv("OTEL_ENDPOINT"); ep != "" {
		endpoint = ep
	}

	// res describes this service to every backend that receives its telemetry.
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(ServiceName),
			attribute.String("service.version", "1.0.0"),
			attribute.String("deployment.environment", "local"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("otel: build resource: %w", err)
	}

	// ── TracerProvider ───────────────────────────────────────────────────────
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(), // collector runs locally without TLS
	)
	if err != nil {
		return nil, fmt.Errorf("otel: create trace exporter: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
		// Sample every request locally; switch to TraceIDRatioBased for prod.
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)

	// ── MeterProvider ────────────────────────────────────────────────────────
	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpoint(endpoint),
		otlpmetrichttp.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("otel: create metric exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(
			// Push metrics to the collector every 15 seconds.
			sdkmetric.NewPeriodicReader(metricExporter,
				sdkmetric.WithInterval(15*time.Second),
			),
		),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(mp)

	// Return a combined shutdown function that flushes both providers.
	shutdown := func(ctx context.Context) error {
		var traceErr, metricErr error
		traceErr = tp.Shutdown(ctx)
		metricErr = mp.Shutdown(ctx)
		if traceErr != nil {
			return traceErr
		}
		return metricErr
	}

	return shutdown, nil
}

// Tracer returns a named tracer from the global TracerProvider.
// Use this in handlers and middleware to start spans:
//
//	tracer := otelcrm.Tracer("handlers")
func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

// Meter returns a named meter from the global MeterProvider.
// Use this to create instruments (counters, histograms, gauges):
//
//	meter := otelcrm.Meter("handlers")
func Meter(name string) metric.Meter {
	return otel.Meter(name)
}

// Status values used in span event attributes to signal outcome.
const (
	StatusPass    = "pass"    // operation completed successfully
	StatusWarning = "warning" // operation completed with a recoverable issue
	StatusDebug   = "debug"   // diagnostic event, not an error
)

// RecordEvent adds a structured span event using the shape agreed in the task:
//
//	{ "event": <action>, "status": pass|warning|debug, "ts": <rfc3339>, "msg": <detail> }
//
// action is a short label for the operation being performed (e.g.
// "create_contact", "auth_login").  status should be one of the Status*
// constants.  msg is a human-readable description — an error message on
// failure, a success detail on the happy path.
//
// Example:
//
//	otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusPass, "user authenticated")
func RecordEvent(span trace.Span, action, status, msg string) {
	span.AddEvent("crm.event", trace.WithAttributes(
		attribute.String("event", action),
		attribute.String("status", status),
		attribute.String("ts", time.Now().UTC().Format(time.RFC3339)),
		attribute.String("msg", msg),
	))
}

// StartSpan is a thin convenience wrapper around tracer.Start that also calls
// RecordEvent with status "pass" and msg "span started".
// It returns the child context (which carries the span) and the span itself.
// The caller must call span.End() when the operation is complete.
//
//	ctx, span := otelcrm.StartSpan(ctx, tracer, "create_contact")
//	defer span.End()
func StartSpan(ctx context.Context, tracer trace.Tracer, action string) (context.Context, trace.Span) {
	ctx, span := tracer.Start(ctx, action)
	RecordEvent(span, action, StatusPass, "span started")
	return ctx, span
}
