// Package datastore implements the interfaces.Datastore interface backed by a
// PostgreSQL database.  All queries use the lib/pq driver.
package datastore

import (
	"crm-api/internal/config"
	"crm-api/internal/interfaces"
	"crm-api/internal/models"
	"crm-api/internal/pkg"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq" // registers the postgres driver with database/sql
)

// DB wraps *sql.DB to satisfy the interfaces.Datastore interface.
type DB struct {
	*sql.DB
}

// NewCRMDb opens a PostgreSQL connection using the values in config and returns
// a Datastore implementation.  It calls log.Fatal on connection failure so that
// misconfiguration is caught at startup.
func NewCRMDb(config *config.AppConfig) interfaces.Datastore {
	conn, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s dbname=%s user=%s port=%d sslmode=disable",
		config.Host, config.DBName, config.User, 5432,
	))
	if err != nil {
		log.Fatal("Error connecting to database: " + err.Error())
	}
	return &DB{conn}
}

// CreateCRMUser inserts a new user record into crm_pltfrm_mgmt_users.
// The password is bcrypt-hashed by pkg.Hash before storage.
// A new UUID is generated for the primary key.
func (d *DB) CreateCRMUser(user *models.CRMUser) error {
	date := time.Now().Format("2006-01-02")

	_, err := d.Query(fmt.Sprintf(
		`insert into crm_pltfrm_mgmt_users values('%s','%s','%s','%s','%s')`,
		uuid.New(), user.Username, pkg.Hash(user.Password), date, date,
	))
	if err != nil {
		log.Println("error saving new CRM User: " + err.Error())
		return errors.New("error when inserting new CRM User: " + err.Error())
	}
	return nil
}

// Login looks up a user by username and verifies the supplied password against
// the stored bcrypt hash.  It returns the matching CRMUser on success, or an
// error if the user is not found or the password is wrong.
func (d *DB) Login(auth *models.AuthLogin) (*models.CRMUser, error) {
	var crmUser models.CRMUser

	query, err := d.Query(fmt.Sprintf(
		`select * from crm_pltfrm_mgmt_users where username='%s'`,
		auth.Username,
	))
	if err != nil {
		log.Fatal("error getting credentials from CRM Database: " + err.Error())
	}

	// Scan the first (and only expected) row.
	for query.Next() {
		query.Scan(&crmUser.ID, &crmUser.Username, &crmUser.Password, &crmUser.CreatedAt, &crmUser.UpdatedAt) //nolint:errcheck
	}

	// Constant-time hash comparison to defend against timing attacks.
	if pkg.CheckHash(auth.Password, crmUser.Password) {
		return &crmUser, nil
	}
	return nil, errors.New("password does not match")
}

// CreateContact inserts a contact into crm_pltfrm_mgmt_contacts and ensures the
// contact category exists in crm_pltfrm_mgmt_contact_category.
// A new UUID is generated for the contact's primary key.
func (d *DB) CreateContact(m *models.Contact, userid string) error {
	contactID := uuid.New()
	contactCategoryID := d.getContactCategoryId(m)

	// Ensure the category row exists; ignore the error if it already does.
	_, err := d.Query(fmt.Sprintf(
		`insert into crm_pltfrm_mgmt_contact_category values('%s','%s')`,
		contactCategoryID, m.Category,
	))
	if err != nil {
		log.Println("category already exists — adding contact to existing category.")
	}

	// Insert the contact record linked to the user and category.
	_, err = d.Query(fmt.Sprintf(
		`insert into crm_pltfrm_mgmt_contacts values('%s','%s','%s','%s','%s','%s')`,
		contactID, m.Name, m.Phone, m.Email, userid, contactCategoryID,
	))
	if err != nil {
		return fmt.Errorf("error creating new contact: %w", err)
	}
	return nil
}

// GetContacts returns all contacts belonging to userId.  When id is non-empty
// the results are filtered to contacts in that contact category.
func (d *DB) GetContacts(id *string, userId string) (*[]models.Contact, error) {
	var contact models.Contact
	var contactList []models.Contact

	var q string

	if id == nil || *id == "" {
		// No category filter — return all contacts for this user.
		q = fmt.Sprintf(`
			SELECT name, phone, email
			FROM crm_pltfrm_mgmt_contacts AS crmc
			WHERE crmc.crm_id='%s'`, userId)
	} else {
		// Filter by contact category ID.
		q = fmt.Sprintf(`
			SELECT name, phone, email
			FROM crm_pltfrm_mgmt_contacts AS crmc
			JOIN crm_pltfrm_mgmt_contact_category AS crmcc
			  ON crmc.contact_category_id = crmcc.id
			WHERE crmc.crm_id = '%s'
			  AND crmcc.id = '%s'`, userId, *id)
	}

	query, err := d.Query(q)
	if err != nil {
		return nil, err
	}

	for query.Next() {
		query.Scan(&contact.Name, &contact.Phone, &contact.Email) //nolint:errcheck
		contactList = append(contactList, contact)
	}

	return &contactList, nil
}

// UserExists reports whether a user with the same username is already in the
// database.  It is used by CreateCRMUser to prevent duplicate accounts.
func (d *DB) UserExists(user *models.CRMUser) bool {
	query, _ := d.Query(fmt.Sprintf(
		`select username from crm_pltfrm_mgmt_users where username='%s'`,
		user.Username,
	))
	return query.Next()
}

// CreateEmailTemplate inserts an email template into crm_pltfrm_mgmt_email_templates
// and associates it with the given userId.
// A new UUID is generated for the template's primary key.
func (d *DB) CreateEmailTemplate(m *models.EmailTemplate, userId string) error {
	templateID := uuid.New()

	_, err := d.Query(fmt.Sprintf(
		`insert into crm_pltfrm_mgmt_email_templates values('%s','%s','%s','%s','%s')`,
		templateID, m.TemplateName, m.Subject, m.Body, userId,
	))
	if err != nil {
		return err
	}
	return nil
}

// getContactCategoryId returns the UUID for the contact category matching
// c.Category.  If the category does not yet exist in the database a new UUID
// is generated and returned; the caller is responsible for inserting the row.
func (d *DB) getContactCategoryId(c *models.Contact) string {
	var existingCategoryID string

	query, _ := d.Query(fmt.Sprintf(
		`select id from crm_pltfrm_mgmt_contact_category where contact_category = '%s'`,
		c.Category,
	))

	// If a matching category exists, return its ID.
	if query.Next() {
		query.Scan(&existingCategoryID) //nolint:errcheck
		return existingCategoryID
	}

	// New category — generate a fresh UUID for the caller to insert.
	return uuid.New().String()
}
