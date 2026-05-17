package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/config"
)

const (
	ContextUserID   = "userID"
	ContextUsername = "username"
	ContextRoles    = "roles"
)

// JWTAuth reads the access token from the "accessToken" cookie or "Authorization: Bearer" header.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractToken(c)
		if tokenStr == "" {
			// No token – allow request to proceed unauthenticated;
			// individual handlers/role checks will reject if needed.
			c.Next()
			return
		}

		claims, err := parseToken(tokenStr)
		if err != nil {
			clearTokenCookies(c) // Clear cookies on invalid token
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success":    false,
				"message":    "Invalid or expired token",
				"statusCode": 401,
			})
			return
		}

		// Inject claims into context
		if sub, ok := claims["sub"].(string); ok {
			if id, err := uuid.Parse(sub); err == nil {
				c.Set(ContextUserID, id)
			}
		}
		if username, ok := claims["username"].(string); ok {
			c.Set(ContextUsername, username)
		}
		if roles, ok := claims["roles"].([]interface{}); ok {
			roleStrings := make([]string, 0, len(roles))
			for _, r := range roles {
				if rs, ok := r.(string); ok {
					roleStrings = append(roleStrings, rs)
				}
			}
			c.Set(ContextRoles, roleStrings)
		}

		c.Next()
	}
}

// RequireAuth aborts with 401 if no authenticated user in context.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, exists := c.Get(ContextUserID); !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success":    false,
				"message":    "Authentication required",
				"statusCode": 401,
			})
			return
		}

		c.Next()
	}
}

// RequireRole aborts with 403 if the user doesn't have one of the required roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRolesRaw, exists := c.Get(ContextRoles)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success":    false,
				"message":    "Access denied",
				"statusCode": 403,
			})
			return
		}

		userRoles, _ := userRolesRaw.([]string)
		for _, required := range roles {
			for _, have := range userRoles {
				if strings.EqualFold(have, "ROLE_"+required) || strings.EqualFold(have, required) {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"success":    false,
			"message":    "Insufficient permissions",
			"statusCode": 403,
		})
	}
}

// GetCurrentUserID returns the authenticated user's UUID from the Gin context.
func GetCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextUserID)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func extractToken(c *gin.Context) string {
	// 1. Cookie
	if cookie, err := c.Cookie("accessToken"); err == nil && cookie != "" {
		return cookie
	}
	// 2. Authorization header
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}
	return ""
}

func parseToken(tokenStr string) (jwt.MapClaims, error) {
	secret := []byte(config.AppCfg.JWT.Secret)
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func clearTokenCookies(c *gin.Context) {
	c.SetCookie("accessToken", "", -1, "/", "", false, true)
	c.SetCookie("refreshToken", "", -1, "/", "", false, true)
}
