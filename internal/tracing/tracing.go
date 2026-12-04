// Package tracing sets up OpenTelemetry tracing for the emojivoto binaries.
package tracing

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"go.opentelemetry.io/contrib/propagators/b3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// shutdownTimeout bounds the final flush, so an unreachable collector cannot
// hold a terminating pod for the exporter's full timeout.
const shutdownTimeout = 5 * time.Second

// Init installs the global propagator and tracer provider. It returns a
// function that flushes buffered spans, waiting at most shutdownTimeout and
// logging any failure; call it once, just before the process exits.
//
// Spans go over OTLP/gRPC, configured through the standard OTEL_EXPORTER_OTLP_*
// variables, but only when OTEL_EXPORTER_OTLP_ENDPOINT or
// OTEL_EXPORTER_OTLP_TRACES_ENDPOINT is set. Without one, trace context is
// still propagated, so a caller's trace passes through this service, but
// nothing is exported.
//
// serviceName is the default service.name; OTEL_SERVICE_NAME overrides it.
// Sampling follows OTEL_TRACES_SAMPLER and defaults to parent-based always-on.
func Init(ctx context.Context, serviceName string) (shutdown func(), err error) {
	// B3 multi-header is what OpenCensus' ochttp emitted, and what Linkerd's
	// proxy understands, so keep it alongside W3C trace context.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
		b3.New(b3.WithInjectEncoding(b3.B3MultipleHeader)),
	))

	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" && os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") == "" {
		return func() {}, nil
	}

	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, err
	}

	// WithFromEnv comes last so that OTEL_SERVICE_NAME and
	// OTEL_RESOURCE_ATTRIBUTES win over the default name.
	res, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithAttributes(semconv.ServiceName(serviceName)),
		resource.WithFromEnv(),
	)
	if err != nil && !errors.Is(err, resource.ErrPartialResource) {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("Failed to flush traces: %v", err)
		}
	}, nil
}
