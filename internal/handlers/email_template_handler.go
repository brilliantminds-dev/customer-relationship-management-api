package handlers

import (
	"crm-api/internal/models"
	otelcrm "crm-api/internal/otel"
	"crm-api/internal/pkg"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// EmailTemplates handles POST /crm-platform-management-api/{user_id}/email/email-templates.
//
// It validates request headers and body, then persists the email template
// associated with the given user.
//
// Responses:
//   - 201 Created        — template saved successfully
//   - 400 Bad Request    — invalid headers or missing template fields
//   - 500 Internal Error — unexpected datastore failure
func (handler *Handler) EmailTemplates(w http.ResponseWriter, r *http.Request) {
	tracer := otelcrm.Tracer("handlers")
	_, span := otelcrm.StartSpan(r.Context(), tracer, "create_email_template")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")

	var emailTemplateRequest models.EmailTemplate

	// Extract the user_id path variable to associate the template with its owner.
	userId := mux.Vars(r)

	// Reject requests with invalid header values before reading the body.
	err := pkg.CheckHeaders(r)
	if err != nil {
		otelcrm.RecordEvent(span, "create_email_template", otelcrm.StatusWarning,
			"invalid request headers")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid header values"}`)) //nolint:errcheck
		return
	}

	// Decode the JSON request body into an EmailTemplate struct.
	json.NewDecoder(r.Body).Decode(&emailTemplateRequest) //nolint:errcheck

	// Validate that all three template fields carry meaningful values.
	err = validateEmailTemplateRequest(&emailTemplateRequest)
	if err != nil {
		otelcrm.RecordEvent(span, "create_email_template", otelcrm.StatusWarning,
			"validation failed: "+err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"Template_Name, Subject, Body must be valid"}`)) //nolint:errcheck
		return
	}

	// Persist the template in the database.
	err = handler.Datastore.CreateEmailTemplate(&emailTemplateRequest, userId["user_id"])
	if err != nil {
		otelcrm.RecordEvent(span, "create_email_template", otelcrm.StatusWarning,
			"datastore error: "+err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`{"error":"%s"}`, err.Error()))) //nolint:errcheck
		return
	}

	otelcrm.RecordEvent(span, "create_email_template", otelcrm.StatusPass,
		"email template '"+emailTemplateRequest.TemplateName+"' created for user: "+userId["user_id"])
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"success":true,"message":"email template created for user"}`)) //nolint:errcheck
}

// validateEmailTemplateRequest returns an error if any of TemplateName,
// Subject, or Body are empty strings.
func validateEmailTemplateRequest(m *models.EmailTemplate) error {
	if m.TemplateName == "" || m.Subject == "" || m.Body == "" {
		return errors.New("invalid values: TemplateName, Subject, and Body are required")
	}
	return nil
}
