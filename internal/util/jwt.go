package util

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTUtil handles JWT token generation and parsing.
type JWTUtil struct {
	secret          []byte
	expirationMs    int64
}

func NewJWTUtil(secret string, expirationMs int64) *JWTUtil {
	return &JWTUtil{secret: []byte(secret), expirationMs: expirationMs}
}

// GenerateToken creates a signed JWT for the given user.
func (j *JWTUtil) GenerateToken(userID uuid.UUID, username string, roles []string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":      userID.String(),
		"username": username,
		"roles":    roles,
		"iat":      now.Unix(),
		"exp":      now.Add(time.Duration(j.expirationMs) * time.Millisecond).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

// ExpiresAt returns the time at which the next generated token would expire.
func (j *JWTUtil) ExpiresAt() time.Time {
	return time.Now().Add(time.Duration(j.expirationMs) * time.Millisecond)
}
