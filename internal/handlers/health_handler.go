// Package handlers contains the HTTP handler functions for the CRM API.
// Each handler is a method on Handler, which embeds the Datastore interface
// and a context so that all handlers share the same dependencies.
package handlers

import (
	"context"
	"crm-api/internal/interfaces"
	otelcrm "crm-api/internal/otel"
	"net/http"
)

// Handler holds the shared dependencies injected into every HTTP handler.
// Embedding interfaces.Datastore keeps the handler layer decoupled from any
// specific database implementation, making unit testing straightforward via mocks.
type Handler struct {
	interfaces.Datastore
	context.Context
}

// GetHealth handles GET /crm-platform-management-api/admin/health.
// It returns HTTP 200 with {"status":"UP"} to signal that the service is
// running.  Load balancers and Kubernetes liveness probes call this endpoint.
func (handler *Handler) GetHealth(w http.ResponseWriter, r *http.Request) {
	tracer := otelcrm.Tracer("handlers")
	_, span := otelcrm.StartSpan(r.Context(), tracer, "get_health")
	defer span.End()

	otelcrm.RecordEvent(span, "get_health", otelcrm.StatusPass, "health check OK")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"UP"}`)) //nolint:errcheck
}
