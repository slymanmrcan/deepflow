package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/user/deepflow/internal/pomodoro"
)

var PomodoroService *pomodoro.Service

func GetPomodoroStatus(c *fiber.Ctx) error {
	return c.JSON(PomodoroService.GetStatus())
}

func StartPomodoro(c *fiber.Ctx) error {
	type Request struct {
		State string `json:"state"`
	}
	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := PomodoroService.Start(pomodoro.State(req.State)); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(PomodoroService.GetStatus())
}

func StopPomodoro(c *fiber.Ctx) error {
	PomodoroService.Stop()
	return c.JSON(PomodoroService.GetStatus())
}
