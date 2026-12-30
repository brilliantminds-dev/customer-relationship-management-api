package pkg

import (
	"golang.org/x/crypto/bcrypt"
)

// Hash generates a bcrypt hash of data using cost factor 14.
// The returned string is safe to store in the database and will never equal
// the original plaintext.
func Hash(data string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(data), 14)
	return string(bytes)
}

// CheckHash reports whether data (plaintext) matches hash (a bcrypt digest).
// It uses a constant-time comparison internally, making it safe against
// timing attacks.
func CheckHash(data string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(data))
	return err == nil
}
