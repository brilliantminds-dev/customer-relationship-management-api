package handlers

import (
	"crm-api/internal/jwt_token"
	"crm-api/internal/models"
	otelcrm "crm-api/internal/otel"
	"crm-api/internal/pkg"
	"encoding/json"
	"fmt"
	"net/http"
)

// AuthLoginHandler handles POST /crm-platform-management-api/auth/login.
//
// It validates request headers and body, delegates credential verification to
// the datastore, and on success returns a signed JWT that the client must
// include in subsequent requests.
//
// Responses:
//   - 200 OK          — credentials valid; body contains {"token":"<jwt>"}
//   - 400 Bad Request — invalid headers, missing fields, or wrong credentials
func (handler Handler) AuthLoginHandler(w http.ResponseWriter, r *http.Request) {
	tracer := otelcrm.Tracer("handlers")
	_, span := otelcrm.StartSpan(r.Context(), tracer, "auth_login")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")

	// Reject requests that carry unexpected or missing header values.
	headerErr := pkg.CheckHeaders(r)
	if headerErr != nil {
		otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusWarning, "invalid request headers")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid header values"}`)) //nolint:errcheck
		return
	}

	var authLogin models.AuthLogin

	// Collect field-level validation errors to return them all at once.
	errResponse := struct {
		ErrorDetails []string `json:"errorDetails"`
	}{}

	// Decode the JSON request body into the AuthLogin struct.
	json.NewDecoder(r.Body).Decode(&authLogin) //nolint:errcheck

	// Validate that username and password are both present.
	errs := validateLoginRequest(&authLogin)
	if len(errs) != 0 {
		otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusWarning,
			fmt.Sprintf("validation failed: %v", errs))
		errResponse.ErrorDetails = errs
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&errResponse) //nolint:errcheck
		return
	}

	// Verify credentials against the database.
	user, authErr := handler.Datastore.Login(&authLogin)
	if authErr != nil {
		otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusWarning,
			"login failed: username or password incorrect")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"login failed. username/password incorrect"}`)) //nolint:errcheck
		return
	}

	// Generate and sign a JWT for the authenticated user.
	genAuthToken := jwt_token.GenerateToken(user)
	token, tokenErr := genAuthToken.SignedString([]byte(models.SECRET))
	if tokenErr != nil {
		otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusWarning,
			"failed to sign JWT: "+tokenErr.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"unable to retrieve auth token. contact CRM Support."}`)) //nolint:errcheck
		return
	}

	otelcrm.RecordEvent(span, "auth_login", otelcrm.StatusPass,
		"user authenticated and JWT issued for user: "+user.Username)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"token":"%v"}`, token))) //nolint:errcheck
}

// validateLoginRequest checks that Username and Password are both non-empty.
// It returns a slice of human-readable error strings; an empty slice means the
// request is valid.
func validateLoginRequest(m *models.AuthLogin) []string {
	errs := []string{}
	if m.Username == "" {
		errs = append(errs, "Username must not be blank")
	}
	if m.Password == "" {
		errs = append(errs, "Password must not be blank")
	}
	return errs
}
