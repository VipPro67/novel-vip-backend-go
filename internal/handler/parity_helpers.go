package handler

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
)

func hasAnyRole(c *gin.Context, expected ...string) bool {
	raw, exists := c.Get(middleware.ContextRoles)
	if !exists {
		return false
	}
	roles, _ := raw.([]string)
	for _, have := range roles {
		for _, want := range expected {
			if strings.EqualFold(have, want) || strings.EqualFold(have, "ROLE_"+want) {
				return true
			}
		}
	}
	return false
}
