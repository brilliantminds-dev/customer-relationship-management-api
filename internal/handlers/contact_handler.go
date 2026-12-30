package handlers

import (
	"crm-api/internal/models"
	otelcrm "crm-api/internal/otel"
	"crm-api/internal/pkg"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// Contact handles both POST and GET requests to
// /crm-platform-management-api/{user_id}/contacts.
//
// POST — creates a new contact and associates it with the given user.
//
//	Responses: 201 Created | 400 Bad Request | 500 Internal Error
//
// GET  — returns all contacts for the user.  Pass the optional `category_id`
//
//	query parameter to filter results to a single contact category.
//	Responses: 200 OK | 404 Not Found
func (handler Handler) Contact(w http.ResponseWriter, r *http.Request) {
	tracer := otelcrm.Tracer("handlers")
	params := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodPost {
		_, span := otelcrm.StartSpan(r.Context(), tracer, "create_contact")
		defer span.End()

		var newContact models.Contact

		// Reject requests with invalid header values before reading the body.
		headerErr := pkg.CheckHeaders(r)
		if headerErr != nil {
			otelcrm.RecordEvent(span, "create_contact", otelcrm.StatusWarning,
				"invalid request headers")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid header values"}`)) //nolint:errcheck
			return
		}

		// Decode the JSON body into a Contact struct.
		json.NewDecoder(r.Body).Decode(&newContact) //nolint:errcheck

		// Validate required fields before hitting the database.
		errs := validateContactRequest(&newContact)
		if len(errs) != 0 {
			otelcrm.RecordEvent(span, "create_contact", otelcrm.StatusWarning,
				fmt.Sprintf("validation failed: %v", errs))
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Name, Phone, Email is required"}`)) //nolint:errcheck
			return
		}

		// Persist the contact; user_id path variable links it to the account.
		err := handler.Datastore.CreateContact(&newContact, params["user_id"])
		if err != nil {
			otelcrm.RecordEvent(span, "create_contact", otelcrm.StatusWarning,
				"datastore error: "+err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(fmt.Sprintf(`{"error":"Error creating contact %s"}`, err.Error()))) //nolint:errcheck
			return
		}

		otelcrm.RecordEvent(span, "create_contact", otelcrm.StatusPass,
			"contact created for user: "+params["user_id"])
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"success":true, "message":"contact created"}`)) //nolint:errcheck
		return
	}

	// GET path — optional category filter via query param.
	_, span := otelcrm.StartSpan(r.Context(), tracer, "get_contacts")
	defer span.End()

	categoryID := r.URL.Query().Get("category_id")

	contacts, err := handler.Datastore.GetContacts(&categoryID, params["user_id"])
	if err != nil {
		otelcrm.RecordEvent(span, "get_contacts", otelcrm.StatusWarning,
			"no contacts found for user: "+params["user_id"])
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"no contacts found for this user"}`)) //nolint:errcheck
		return
	}

	otelcrm.RecordEvent(span, "get_contacts", otelcrm.StatusPass,
		"contacts retrieved for user: "+params["user_id"])
	json.NewEncoder(w).Encode(&contacts) //nolint:errcheck
}

// validateContactRequest checks that all required Contact fields are non-empty.
// It returns a slice of error strings; an empty slice means the request is valid.
func validateContactRequest(c *models.Contact) []string {
	errs := []string{}
	if c.Name == "" || c.Phone == "" || c.Email == "" || c.Category == "" {
		errs = append(errs, "Name, Phone, Email, Contact Type is required.")
	}
	return errs
}
