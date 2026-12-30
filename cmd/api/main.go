// Package main is the entry point for the CRM Platform Management API.
// It initialises OpenTelemetry, wires together configuration, the database
// layer, HTTP handlers and middleware, then starts a TLS server on port 8443.
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"crm-api/internal/config"
	"crm-api/internal/datastore"
	"crm-api/internal/handlers"
	"crm-api/internal/interfaces"
	"crm-api/internal/middleware"
	otelcrm "crm-api/internal/otel"
)

// newHandler constructs a Handler that holds a Datastore implementation and
// a context, satisfying the HandlerInterface contract.
func newHandler(db interfaces.Datastore, ctx context.Context) *handlers.Handler {
	return &handlers.Handler{Datastore: db, Context: ctx}
}

func main() {
	ctx := context.Background()

	// ── OpenTelemetry ────────────────────────────────────────────────────────
	// Init registers a global TracerProvider and MeterProvider that push
	// OTLP/HTTP telemetry to the collector at localhost:4318 (or the value of
	// the OTEL_ENDPOINT environment variable).
	// The returned shutdown function flushes all in-flight spans and metrics
	// before the process exits — always call it via defer.
	otelShutdown, err := otelcrm.Init(ctx)
	if err != nil {
		log.Fatalf("failed to initialise OpenTelemetry: %v", err)
	}
	defer func() {
		if shutdownErr := otelShutdown(ctx); shutdownErr != nil {
			log.Printf("otel shutdown error: %v", shutdownErr)
		}
	}()

	// ── App config & datastore ───────────────────────────────────────────────
	appConfig := config.GetAppConfig()
	db := datastore.NewCRMDb(appConfig)
	handler := newHandler(db, ctx)

	// ── Router ───────────────────────────────────────────────────────────────
	router := mux.NewRouter()

	// Structured request logging (method, URL, host, timestamp).
	router.Use(middleware.LoggingMiddleware)

	// Health check — used by load balancers and container orchestrators.
	router.HandleFunc("/crm-platform-management-api/admin/health",
		handler.GetHealth).Methods(http.MethodGet)

	// User provisioning — creates a new CRM platform account.
	router.HandleFunc("/crm-platform-management-api/create-user",
		handler.CreateCRMUser).Methods(http.MethodPost)

	// Authentication — validates credentials and returns a signed JWT.
	router.HandleFunc("/crm-platform-management-api/auth/login",
		handler.AuthLoginHandler).Methods(http.MethodPost)

	// Contacts — POST to create, GET to list (optional ?category_id= filter).
	router.HandleFunc("/crm-platform-management-api/{user_id}/contacts",
		handler.Contact).Methods(http.MethodPost, http.MethodGet)

	// Email templates — POST to create a reusable template for a user.
	router.HandleFunc("/crm-platform-management-api/{user_id}/email/email-templates",
		handler.EmailTemplates).Methods(http.MethodPost)

	// ── OTel HTTP instrumentation ────────────────────────────────────────────
	// otelhttp.NewHandler wraps the entire router so that every inbound request
	// automatically:
	//   - starts a server-side root span named after the service
	//   - propagates W3C traceparent / tracestate headers from the caller
	//   - records http.method, http.route, http.status_code, and net.host.name
	//     as span attributes
	//   - writes the completed span to the OTLP collector on :4318
	//
	// The service name passed here ("crm-api") appears in the collector and the
	// desktop viewer so traces are grouped correctly.
	instrumentedRouter := otelhttp.NewHandler(router, otelcrm.ServiceName)

	// ── TLS server on :8443 ─────────────────────────────────────────────────
	// The instrumented router (not the bare mux) is handed to ListenAndServeTLS
	// so every request flows through the OTel handler before hitting any route.
	const addr = ":8443"
	log.Printf("CRM API starting — https://0.0.0.0%s", addr)
	log.Fatal(http.ListenAndServeTLS(addr,
		"certs/server.crt",
		"certs/server.key",
		instrumentedRouter, // ← router wrapped in otelhttp.NewHandler
	))
}
