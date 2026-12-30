package handlers

import (
	"crm-api/internal/models"
	otelcrm "crm-api/internal/otel"
	"crm-api/internal/pkg"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// CreateCRMUser handles POST /crm-platform-management-api/create-user.
//
// It validates request headers and body, checks that the username is not
// already taken, then persists the new user with a bcrypt-hashed password.
//
// Responses:
//   - 201 Created        — user successfully created
//   - 400 Bad Request    — invalid headers, validation errors, or duplicate username
//   - 500 Internal Error — unexpected datastore failure
func (handler *Handler) CreateCRMUser(w http.ResponseWriter, r *http.Request) {
	tracer := otelcrm.Tracer("handlers")
	_, span := otelcrm.StartSpan(r.Context(), tracer, "create_crm_user")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")

	// Reject requests that carry unexpected or missing header values.
	headerErr := pkg.CheckHeaders(r)
	if headerErr != nil {
		otelcrm.RecordEvent(span, "create_crm_user", otelcrm.StatusWarning,
			"invalid request headers")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid header values"}`)) //nolint:errcheck
		return
	}

	var newCRMUser models.CRMUser

	// Collect field-level validation errors so they can be returned together.
	errResponse := struct {
		Error []string `json:"error"`
	}{}

	// Decode the JSON request body into the CRMUser struct.
	json.NewDecoder(r.Body).Decode(&newCRMUser) //nolint:errcheck

	// Run business-rule validation (required fields, password complexity).
	errs := validateRequest(&newCRMUser)
	if len(errs) != 0 {
		otelcrm.RecordEvent(span, "create_crm_user", otelcrm.StatusWarning,
			fmt.Sprintf("validation failed: %v", errs))
		errResponse.Error = errs
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&errResponse) //nolint:errcheck
		return
	}

	// Reject duplicate usernames before attempting an insert.
	if exists := handler.Datastore.UserExists(&newCRMUser); exists {
		otelcrm.RecordEvent(span, "create_crm_user", otelcrm.StatusWarning,
			"user already exists: "+newCRMUser.Username)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"User already exists"}`)) //nolint:errcheck
		return
	}

	// Persist the new user; the datastore hashes the password before storage.
	createCRMErr := handler.Datastore.CreateCRMUser(&newCRMUser)
	if createCRMErr != nil {
		otelcrm.RecordEvent(span, "create_crm_user", otelcrm.StatusWarning,
			"datastore error: "+createCRMErr.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(createCRMErr.Error())) //nolint:errcheck
		return
	}

	otelcrm.RecordEvent(span, "create_crm_user", otelcrm.StatusPass,
		"CRM user created: "+newCRMUser.Username)
	w.WriteHeader(http.StatusCreated)
}

// validateRequest enforces the following rules on a new CRM user:
//   - Username must not be empty.
//   - Password must not be empty and must be at least 8 characters.
//   - Password must contain at least two special characters from "!@#$%^&*".
//
// It returns a slice of human-readable error strings; an empty slice means the
// request is valid.
func validateRequest(m *models.CRMUser) []string {
	errorDetails := []string{}
	if m.Username == "" {
		errorDetails = append(errorDetails, "Username cannot be null")
	}
	if m.Password == "" {
		errorDetails = append(errorDetails, "Password cannot be null")
	}
	if len(m.Password) < 7 {
		errorDetails = append(errorDetails, "Password must be at least 8 characters")
	}
	if checkSpecialCharacters(m.Password) < 2 {
		errorDetails = append(errorDetails, "Password must have two special characters")
	}
	return errorDetails
}

// checkSpecialCharacters counts how many characters in password belong to the
// set "!@#$%^&*".  Used by validateRequest to enforce the complexity rule.
func checkSpecialCharacters(password string) int {
	const specialChars = "!@#$%^&*"
	count := 0
	for _, ch := range strings.Split(password, "") {
		if strings.ContainsAny(ch, specialChars) {
			count++
		}
	}
	return count
}
