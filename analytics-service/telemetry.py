"""Stable metric contract and correlated application logs."""
import json
import time
from flask import g, request
from opentelemetry import metrics, trace

def install_http_metrics(app):
    meter = metrics.get_meter("togglemaster")
    count = meter.create_counter("togglemaster_http_requests")
    duration = meter.create_histogram("togglemaster_http_duration", unit="s")

    @app.before_request
    def started():
        g.tm_start = time.perf_counter()

    @app.after_request
    def completed(response):
        # Analytics is a worker; its health requests remain visible separately.
        if request.path == "/health" and "analytics-service" != "analytics-service":
            return response
        attrs = {"route": str(request.url_rule or "unmatched"),
                 "method": request.method, "code": str(response.status_code)}
        count.add(1, attrs)
        duration.record(time.perf_counter() - g.tm_start, attrs)
        ctx = trace.get_current_span().get_span_context()
        print(json.dumps({"message": "request completed", "service.name": "analytics-service",
                          "trace_id": format(ctx.trace_id, "032x"),
                          "span_id": format(ctx.span_id, "016x"),
                          "code": response.status_code}), flush=True)
        return response
