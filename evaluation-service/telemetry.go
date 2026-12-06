package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/felixge/httpsnoop"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

func observedHTTP(route string, next http.Handler) http.Handler {
	meter := otel.Meter("togglemaster")
	// Auth's canonical counter remains the native Prometheus scrape.
	// A separate OTLP counter avoids double counting in the shared dashboard.
	count, err := meter.Int64Counter("togglemaster_http_requests")
	if err != nil { log.Printf("metric counter: %v", err) }
	duration, durErr := meter.Float64Histogram("togglemaster_http_duration", metric.WithUnit("s"))
	if durErr != nil { log.Printf("metric histogram: %v", durErr) }
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := httpsnoop.CaptureMetrics(next, w, r)
		attrs := metric.WithAttributes(attribute.String("route", route), attribute.String("method", r.Method), attribute.String("code", strconv.Itoa(m.Code)))
		if err == nil { count.Add(r.Context(), 1, attrs) }
		if durErr == nil { duration.Record(r.Context(), m.Duration.Seconds(), attrs) }
		sc := trace.SpanContextFromContext(r.Context())
		log.Printf("service=evaluation-service route=%s code=%d trace_id=%s span_id=%s", route, m.Code, sc.TraceID(), sc.SpanID())
	})
}
