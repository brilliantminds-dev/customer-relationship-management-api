package interfaces

import "net/http"

// HandlerInterface defines the HTTP handler methods that the router expects.
// Keeping this as an interface allows the routing setup in main.go to stay
// decoupled from the concrete Handler struct.
type HandlerInterface interface {
	// GetHealth reports the service liveness status.
	GetHealth(w http.ResponseWriter, r *http.Request)

	// CreateCRMUser provisions a new CRM platform account.
	CreateCRMUser(w http.ResponseWriter, r *http.Request)

	// AuthLoginHandler authenticates a user and returns a signed JWT.
	AuthLoginHandler(w http.ResponseWriter, r *http.Request)

	// Contact handles both contact creation (POST) and listing (GET).
	Contact(w http.ResponseWriter, r *http.Request)

	// EmailTemplates persists a new reusable email template for a user.
	EmailTemplates(w http.ResponseWriter, r *http.Request)
}
