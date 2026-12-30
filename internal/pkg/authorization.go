// Package pkg provides shared utility functions used across the CRM API,
// including header validation and password hashing.
package pkg

import (
	"crm-api/internal/models"
	"errors"
	"net/http"
	"slices"
)

// CheckHeaders validates the three required HTTP headers on every request:
//
//   - Accept        must be "application/json"
//   - Content-Type  must be "application/json"
//   - Client-Id     must be one of the recognised CRM client identifiers
//     (CRM_ADMIN, CRM_USER, CRM_READ_ONLY)
//
// It returns an error if any header is missing or holds an unexpected value,
// and nil when all headers are valid.
func CheckHeaders(r *http.Request) error {
	accept := r.Header.Get("Accept")
	contentType := r.Header.Get("Content-Type")
	clientID := r.Header.Get("Client-Id")

	const headerValue = "application/json"

	// validClientIDs lists the only accepted values for the Client-Id header.
	validClientIDs := []string{models.CRM_ADMIN, models.CRM_USER, models.CRM_READ_ONLY}

	if accept != headerValue || contentType != headerValue || !slices.Contains(validClientIDs, clientID) {
		return errors.New("invalid header values")
	}

	return nil
}
