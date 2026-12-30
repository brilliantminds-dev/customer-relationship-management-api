// Package interfaces defines the contracts (interfaces) that decouple the
// handler layer from concrete implementations, enabling dependency injection
// and straightforward unit testing with mocks.
package interfaces

import "crm-api/internal/models"

// Datastore is the contract that every database backend must satisfy.
// The concrete implementation lives in the datastore package; the mock
// implementation lives in the mocks package.
type Datastore interface {
	// CreateCRMUser persists a new CRM platform user.
	CreateCRMUser(user *models.CRMUser) error

	// Login verifies credentials and returns the matching user on success.
	Login(auth *models.AuthLogin) (*models.CRMUser, error)

	// UserExists reports whether a user with the same username already exists.
	UserExists(user *models.CRMUser) bool

	// CreateContact stores a new contact and links it to the given CRM user ID.
	CreateContact(m *models.Contact, s string) error

	// GetContacts returns all contacts for userId, optionally filtered by
	// contact-category ID (id).
	GetContacts(id *string, userId string) (*[]models.Contact, error)

	// CreateEmailTemplate stores a new email template for the given user ID.
	CreateEmailTemplate(m *models.EmailTemplate, userId string) error
}
