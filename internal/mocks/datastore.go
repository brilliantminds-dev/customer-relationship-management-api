// Package mocks provides in-memory implementations of the interfaces.Datastore
// interface for use in unit tests.  None of these methods touch a real database.
package mocks

import (
	"crm-api/internal/models"
	"time"
)

// mockDatastore is a no-op implementation of interfaces.Datastore.
// Fields can be added to control return values per test case as needed.
type mockDatastore struct{}

// NewMockDatastore returns a fresh mockDatastore ready for use in tests.
func NewMockDatastore() *mockDatastore {
	return &mockDatastore{}
}

// CreateCRMUser is a no-op stub; it always reports success.
func (m *mockDatastore) CreateCRMUser(user *models.CRMUser) error {
	return nil
}

// UserExists always reports that the user does not exist, allowing create-user
// tests to reach the insert path without hitting a duplicate-user guard.
func (m *mockDatastore) UserExists(user *models.CRMUser) bool {
	return false
}

// CreateContact is a no-op stub; it always reports success.
func (m *mockDatastore) CreateContact(c *models.Contact, s string) error {
	return nil
}

// GetContacts returns an empty contact list and no error.
func (m *mockDatastore) GetContacts(id *string, params string) (*[]models.Contact, error) {
	return &[]models.Contact{}, nil
}

// Login returns a hard-coded CRMUser regardless of the supplied credentials.
// Tests that rely on a failed login should override this behaviour or extend the
// mock with a configurable error field.
func (m *mockDatastore) Login(auth *models.AuthLogin) (*models.CRMUser, error) {
	return &models.CRMUser{
		ID:        "abc-123-456-dfgh",
		Username:  "test-user",
		Password:  "password",
		CreatedAt: time.Now().Format(time.RFC3339),
		UpdatedAt: time.Now().Format(time.RFC3339),
	}, nil
}

// CreateEmailTemplate is a no-op stub; it always reports success.
func (m *mockDatastore) CreateEmailTemplate(e *models.EmailTemplate, s string) error {
	return nil
}
