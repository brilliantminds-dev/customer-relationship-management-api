# CRM Platform Management API

A RESTful HTTPS API for managing CRM users, contacts, and email templates, with built-in distributed tracing and metrics via OpenTelemetry.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | **Go 1.24** |
| HTTP router | **gorilla/mux** |
| Authentication | **JWT** (HS256 via golang-jwt/v4) — issued on login, `Client-Id` header required on every request |
| Transport security | **TLS 1.2+** — `ListenAndServeTLS` on port **8443** using the cert/key in `certs/` |
| Datastore | **PostgreSQL** (lib/pq driver) |
| Observability | **OpenTelemetry SDK** — OTLP/HTTP traces and metrics |
| OTel collector | **otel/opentelemetry-collector-contrib** — receives, batches, and forwards telemetry |
| Trace viewer | **otel-desktop-viewer** — browser UI at `http://localhost:7777` |
| Containerisation | **Docker** (multi-stage Alpine build) + **Docker Compose** |
| Task runner | **Task** (Taskfile.yml) |
| Pre-commit hooks | **pre-commit** — gofmt, goimports, gosec, govulncheck, unit tests |
| CI/CD | **GitHub Actions** — lint, test, security scan, vuln check, Docker build on every push/PR; image publish on semver tag |

---

## TLS and the `certs/` folder

The API serves exclusively over HTTPS. `net/http.ListenAndServeTLS` requires a certificate file and a private key file at startup — both live in `certs/`.

```
certs/
  server.crt   ← X.509 certificate (self-signed for local dev)
  server.key   ← RSA private key
```

**Why TLS?**
Every request carries sensitive data: passwords, JWT tokens, and contact PII. Without TLS this data travels in plaintext and can be read by anyone with network access. TLS encrypts the connection so only the client and server can read it.

**Why self-signed for local development?**
A self-signed certificate lets you run a fully HTTPS stack locally without paying for or configuring a CA-issued certificate. The trade-off is that browsers and `curl` reject it by default because no trusted CA signed it.

Working with self-signed certs:

```bash
# Skip cert verification (dev only — never in production)
curl -k https://localhost:8443/crm-platform-management-api/admin/health

# Trust the cert explicitly
curl --cacert certs/server.crt https://localhost:8443/crm-platform-management-api/admin/health
```

**In production** replace `server.crt` and `server.key` with a certificate issued by a trusted CA (Let's Encrypt, your company's internal PKI). No code change is needed — only the files in `certs/` change.

The Dockerfile copies `certs/server.crt` into the Alpine trust store and runs `update-ca-certificates` so the container trusts the cert for any outbound TLS calls it makes.


---

## Prerequisites

- [Go 1.24+](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Task](https://taskfile.dev/installation/) — `brew install go-task`
- [PostgreSQL](https://postgresapp.com/downloads.html) — run `internal/scripts/crm_table_schema.sql` to create the schema

---

## Quick start

```bash
# Start the full observability stack + API
task compose-up

# Hit the health endpoint
curl -k https://localhost:8443/crm-platform-management-api/admin/health
# → {"status":"UP"}

# Open the trace viewer
open http://localhost:7777
```

---

## Running locally without Docker

```bash
task run     # start the API (requires PostgreSQL and an OTel collector on :4318)
task test    # run unit tests
task build   # compile binary to bin/crm-api
```

---

## Pre-commit hooks

**One-time setup** — installs pre-commit (via pip3 if needed) and wires up the git hooks:

```bash
task precommit
```

**Run all hooks manually against every file:**

```bash
task precommit-run
```

| Hook | What it checks |
|---|---|
| `trailing-whitespace` | Strips trailing whitespace |
| `end-of-file-fixer` | Ensures files end with a newline |
| `check-yaml` | Validates YAML syntax (Taskfile, docker-compose, collector config, openapi.yaml) |
| `go-fmt` | Fails if any `.go` file needs `gofmt` reformatting |
| `go-imports` | Fails if import blocks are unsorted (stdlib → third-party → local) |
| `gosec` | Static security analysis — SQL injection, weak crypto, hardcoded secrets |
| `govulncheck` | Checks the dependency graph against the Go vulnerability database |
| `go-unit-tests` | Runs `go test ./...` to catch regressions before they reach CI |

---

## GitHub Actions workflows

| Workflow | Trigger | Jobs |
|---|---|---|
| `ci.yml` | Push / PR to `main` | lint · test (race detector) · gosec · govulncheck · build binary + Docker image |
| `release.yml` | Push of a `v*.*.*` tag | tests · build · push versioned image to `ghcr.io` |

---

## OpenTelemetry

The API initialises a **TracerProvider** and **MeterProvider** at startup (`internal/otel/otel.go`), exporting via **OTLP/HTTP** to `localhost:4318` (override with `OTEL_ENDPOINT`).

Every handler starts a child span and records a structured event at each significant point:

```json
{
  "event":  "create_contact",
  "status": "pass",
  "ts":     "2025-01-15T14:32:01Z",
  "msg":    "contact created for user: abc-123"
}
```

`status` is one of `pass`, `warning`, or `debug`. The gorilla/mux router is wrapped with `otelmux.Middleware` so every HTTP request automatically becomes a root span with method, route, and status code attached.

| Service | Address |
|---|---|
| CRM API (HTTPS) | `https://localhost:8443` |
| OTLP HTTP | `localhost:4318` |
| OTLP gRPC | `localhost:4317` |
| Trace viewer UI | `http://localhost:7777` |
| Collector metrics | `http://localhost:8888/metrics` |

---

## API Definition

[![View Interactive Docs](https://img.shields.io/badge/View_Interactive_Docs-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)](https://editor.swagger.io?url=https://raw.githubusercontent.com/brilliantminds-dev/customer-relationship-management-api/refs/heads/main/openapi.yaml)

The full API is described in **[`openapi.yaml`](./openapi.yaml)** (OpenAPI 3.1).

You can explore it interactively in any OpenAPI viewer:

```bash
# Swagger UI via Docker (no install needed)
docker run --rm -p 9090:8080 \
  -e SWAGGER_JSON=/spec/openapi.yaml \
  -v $(pwd)/openapi.yaml:/spec/openapi.yaml \
  swaggerapi/swagger-ui

# Then open: http://localhost:9090
```

Or paste the contents of `openapi.yaml` into [editor.swagger.io](https://editor.swagger.io).

---

### Required headers

Every endpoint (except `/admin/health`) requires these three headers:

| Header | Value |
|---|---|
| `Accept` | `application/json` |
| `Content-Type` | `application/json` |
| `Client-Id` | `CRM-ADMIN` \| `CRM USER` \| `CRM_READ_ONLY` |

---

### Endpoints

#### `GET /crm-platform-management-api/admin/health`

Liveness check. No headers required.

| Status | Meaning |
|---|---|
| `200 OK` | Service is running |

```bash
curl -k https://localhost:8443/crm-platform-management-api/admin/health
```
```json
{"status":"UP"}
```

---

#### `POST /crm-platform-management-api/create-user`

Provision a new CRM account. Password must be ≥ 8 characters with at least two special characters (`!@#$%^&*`).

| Status | Meaning |
|---|---|
| `201 Created` | User created |
| `400 Bad Request` | Validation errors or duplicate username |
| `500 Internal Server Error` | Datastore failure |

```bash
curl -k --location 'https://localhost:8443/crm-platform-management-api/create-user' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN' \
  --data-raw '{"username":"javar","password":"temp123!@#"}'
```

**400 — validation error body:**
```json
{"error": ["Password must be at least 8 characters", "Password must have two special characters"]}
```

---

#### `POST /crm-platform-management-api/auth/login`

Authenticate and receive a signed JWT (valid 24 hours).

| Status | Meaning |
|---|---|
| `200 OK` | Credentials valid — JWT returned |
| `400 Bad Request` | Missing fields or wrong credentials |

```bash
curl -k --location 'https://localhost:8443/crm-platform-management-api/auth/login' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN' \
  --data-raw '{"username":"javar","password":"temp123!@#"}'
```
```json
{"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}
```

---

#### `POST /crm-platform-management-api/{user_id}/contacts`

Create a contact for the given CRM user. `contact_type` is a free-text category label.

| Path param | Type | Description |
|---|---|---|
| `user_id` | UUID | Owning CRM user |

| Status | Meaning |
|---|---|
| `201 Created` | Contact saved |
| `400 Bad Request` | Invalid headers or missing fields |
| `500 Internal Server Error` | Datastore failure |

```bash
curl -k --location 'https://localhost:8443/crm-platform-management-api/1e305377-0fd7-4985-9ebc-d97733e6f71f/contacts' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN' \
  --data-raw '{"name":"Javar Harris","phone":"804-455-1234","email":"jharris@gmail.com","contact_type":"personal"}'
```
```json
{"success": true, "message": "contact created"}
```

---

#### `GET /crm-platform-management-api/{user_id}/contacts`

List all contacts for a user. Filter by category with `?category_id=<uuid>`.

| Path param | Type | Description |
|---|---|---|
| `user_id` | UUID | Owning CRM user |

| Query param | Type | Required | Description |
|---|---|---|---|
| `category_id` | UUID | No | Filter to a single contact category |

| Status | Meaning |
|---|---|
| `200 OK` | Contact list (may be empty array) |
| `404 Not Found` | No contacts found |

```bash
# All contacts
curl -k 'https://localhost:8443/crm-platform-management-api/1e305377-0fd7-4985-9ebc-d97733e6f71f/contacts' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN'

# Filtered by category
curl -k '...contacts?category_id=12c6f814-a7ff-4c4f-a769-bae422920e52' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN'
```
```json
[
  {"name": "Javar Harris", "phone": "804-455-1234", "email": "jharris@gmail.com"}
]
```

---

#### `POST /crm-platform-management-api/{user_id}/email/email-templates`

Create a reusable email template for a user. Supports `{name}` and `{company_name}` placeholders in `subject` and `body`.

| Path param | Type | Description |
|---|---|---|
| `user_id` | UUID | Owning CRM user |

| Status | Meaning |
|---|---|
| `201 Created` | Template saved |
| `400 Bad Request` | Invalid headers or missing fields |
| `500 Internal Server Error` | Datastore failure |

```bash
curl -k --location 'https://localhost:8443/crm-platform-management-api/1e305377-0fd7-4985-9ebc-d97733e6f71f/email/email-templates' \
  --header 'Accept: application/json' \
  --header 'Content-Type: application/json' \
  --header 'Client-Id: CRM-ADMIN' \
  --data '{
    "template_name": "greeting_email_template",
    "subject": "Follow up - {name}",
    "body": "Hello {name}, Thank you for contacting us at {company_name}."
  }'
```
```json
{"success": true, "message": "email template created for user"}
```

---

## Database schema

![schema](images/img.png)

```bash
psql -d your_db -f internal/scripts/crm_table_schema.sql
```
