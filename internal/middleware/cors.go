package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// CORS configures Cross-Origin Resource Sharing for the given allowed origins.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[strings.TrimSpace(o)] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		allowed := ""
		if originSet[origin] {
			allowed = origin
		} else if len(allowedOrigins) == 1 && allowedOrigins[0] == "*" {
			allowed = "*"
		}

		if allowed != "" {
			c.Header("Access-Control-Allow-Origin", allowed)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin,Content-Type,Accept,Authorization,Cookie")
			c.Header("Access-Control-Max-Age", "3600")
			c.Header("Vary", "Origin")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Logger is a minimal HTTP request logger using Gin's built-in writer.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method

		gin.DefaultWriter.Write([]byte(
			time.Now().Format(time.RFC3339) + " | " +
				method + " " + path + " | " +
				strings.Repeat(" ", max(0, 7-len(method))) +
				"status=" + itoa(status) +
				" duration=" + duration.String() + "\n",
		))
	}
}

func itoa(n int) string {
	return strings.TrimSpace(strings.Replace("   "+string(rune('0'+n/100))+string(rune('0'+(n/10)%10))+string(rune('0'+n%10)), " ", "", -1))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
