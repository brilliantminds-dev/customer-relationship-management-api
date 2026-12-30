// Package jwt_token provides helpers for generating signed JWT tokens used in
// the CRM API authentication flow.
package jwt_token

import (
	"crm-api/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// GenerateToken creates an unsigned HS256 JWT for the given CRM user.
// The token embeds the user's ID as the "id" claim and sets an expiration of
// 24 hours from the current time.
//
// The caller is responsible for signing the token with the application secret:
//
//	token, err := GenerateToken(user).SignedString([]byte(models.SECRET))
func GenerateToken(user *models.CRMUser) *jwt.Token {
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":         user.ID,
		"expiration": time.Now().Add(time.Hour * 24).Unix(),
	})
	return claims
}
