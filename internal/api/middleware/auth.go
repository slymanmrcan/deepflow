package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// APIKey enforces an optional shared token for API access.
// If expectedToken is empty, auth is disabled.
func APIKey(expectedToken string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if expectedToken == "" {
			return c.Next()
		}

		// Allow liveness checks without auth.
		if c.Path() == "/api/health" {
			return c.Next()
		}

		token := strings.TrimSpace(c.Get("X-DeepFlow-Token"))
		if token == "" {
			auth := strings.TrimSpace(c.Get("Authorization"))
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				token = strings.TrimSpace(auth[7:])
			}
		}

		if token != expectedToken {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		return c.Next()
	}
}
