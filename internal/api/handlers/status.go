package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/user/deepflow/internal/platform"
)

var startTime = time.Now()

// GetStatus returns the daemon status
func GetStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":            "running",
		"uptime":            time.Since(startTime).String(),
		"version":           "1.0.0",
		"is_elevated":       platform.IsElevated(),
		"blocker_available": platform.IsElevated(),
	})
}

// GetHealth returns the health check
func GetHealth(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "healthy",
	})
}
