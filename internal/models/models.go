// Package models defines the domain types shared across the CRM API and the
// constants used for access-control header values and JWT signing.
package models

// CRMUser represents a registered user of the CRM platform.
type CRMUser struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// AuthLogin holds the credentials submitted to the login endpoint.
type AuthLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Contact is a person or organisation stored against a CRM user's account.
// Fields tagged with `json:",omitempty"` are intentionally excluded from API
// responses to avoid leaking internal identifiers.
type Contact struct {
	ID                string `json:"id,omitempty"`
	Name              string `json:"name"`
	Phone             string `json:"phone"`
	Email             string `json:"email"`
	Category          string `json:"contact_type,omitempty"`
	CRMID             string `json:",omitempty"` // internal CRM user foreign key — not exposed in responses
	ContactCategoryID string `json:",omitempty"` // internal category foreign key — not exposed in responses
}

// EmailTemplate is a reusable email body/subject pair owned by a CRM user.
type EmailTemplate struct {
	ID           string `json:"id"`
	TemplateName string `json:"template_name"`
	Subject      string `json:"subject"`
	Body         string `json:"body"`
}

// Client-Id header values that the API accepts.
// Every request must carry one of these values in the Client-Id header.
const (
	CRM_ADMIN     = "CRM-ADMIN"     // full administrative access
	CRM_USER      = "CRM USER"      // standard user access
	CRM_READ_ONLY = "CRM_READ_ONLY" // read-only access
)

// SECRET is the HMAC key used to sign and verify JWT tokens.
// In production this value should be loaded from an environment variable or
// a secrets manager — never hard-coded.
const SECRET = "jwt-auth-test-token"
