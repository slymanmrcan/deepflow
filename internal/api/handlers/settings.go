package handlers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/user/deepflow/internal/database"
	"gorm.io/gorm"
)

type AppSettingsResponse struct {
	TrackerIntervalSeconds int `json:"tracker_interval_seconds"`
	RetentionDays          int `json:"retention_days"`
}

func GetAppSettings(c *fiber.Ctx) error {
	interval := 10
	if TrackerService != nil {
		interval = TrackerService.GetIntervalSeconds()
	}
	retention := loadIntSettingOrDefault("activity_retention_days", 365)

	return c.JSON(AppSettingsResponse{
		TrackerIntervalSeconds: interval,
		RetentionDays:          retention,
	})
}

func UpdateAppSettings(c *fiber.Ctx) error {
	type Request struct {
		TrackerIntervalSeconds int `json:"tracker_interval_seconds"`
		RetentionDays          int `json:"retention_days"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.TrackerIntervalSeconds < 5 || req.TrackerIntervalSeconds > 300 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "tracker_interval_seconds must be between 5 and 300",
		})
	}

	if TrackerService != nil {
		TrackerService.SetIntervalSeconds(req.TrackerIntervalSeconds)
	}

	if err := upsertSetting("tracker_interval_seconds", strconv.Itoa(req.TrackerIntervalSeconds), "Activity tracker collection interval in seconds"); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not save settings",
		})
	}

	if req.RetentionDays < 30 || req.RetentionDays > 3650 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "retention_days must be between 30 and 3650",
		})
	}
	if err := upsertSetting("activity_retention_days", strconv.Itoa(req.RetentionDays), "How many days of activity data are retained"); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not save retention setting",
		})
	}

	return c.JSON(AppSettingsResponse{
		TrackerIntervalSeconds: req.TrackerIntervalSeconds,
		RetentionDays:          req.RetentionDays,
	})
}

func ResetActivityData(c *fiber.Ctx) error {
	if strings.ToLower(c.Query("confirm")) != "yes" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing confirm=yes",
		})
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not begin transaction",
		})
	}

	if err := tx.Exec("DELETE FROM activities").Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not clear activities",
		})
	}
	if err := tx.Exec("DELETE FROM daily_stats").Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not clear daily stats",
		})
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not commit transaction",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Activity data reset successfully",
	})
}

func PurgeOldActivityData(c *fiber.Ctx) error {
	days := parseDaysWithDefault(c.Query("days"), loadIntSettingOrDefault("activity_retention_days", 365))
	if days < 30 || days > 3650 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "days must be between 30 and 3650",
		})
	}
	if strings.ToLower(c.Query("confirm")) != "yes" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing confirm=yes",
		})
	}

	cutoff := time.Now().In(time.Local).AddDate(0, 0, -days)
	cutoffDate := cutoff.Format("2006-01-02")

	tx := database.DB.Begin()
	if tx.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not begin transaction",
		})
	}

	resultActivities := tx.Where("started_at < ?", cutoff).Delete(&database.Activity{})
	if resultActivities.Error != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not purge activities",
		})
	}

	resultStats := tx.Where("date < ?", cutoffDate).Delete(&database.DailyStats{})
	if resultStats.Error != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not purge daily stats",
		})
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not commit purge transaction",
		})
	}

	return c.JSON(fiber.Map{
		"message":             "Purge completed",
		"days":                days,
		"deleted_activities":  resultActivities.RowsAffected,
		"deleted_daily_stats": resultStats.RowsAffected,
	})
}

func VacuumDatabase(c *fiber.Ctx) error {
	if strings.ToLower(c.Query("confirm")) != "yes" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing confirm=yes",
		})
	}

	if err := database.DB.Exec("VACUUM").Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("VACUUM failed: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"message": "VACUUM completed",
	})
}

func upsertSetting(key, value, description string) error {
	var existing database.Setting
	err := database.DB.First(&existing, "key = ?", key).Error
	if err == nil {
		existing.Value = value
		existing.Description = description
		return database.DB.Save(&existing).Error
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	setting := database.Setting{
		Key:         key,
		Value:       value,
		Description: description,
	}
	return database.DB.Create(&setting).Error
}

func loadIntSettingOrDefault(key string, fallback int) int {
	var setting database.Setting
	if err := database.DB.First(&setting, "key = ?", key).Error; err != nil {
		return fallback
	}
	v, err := strconv.Atoi(setting.Value)
	if err != nil {
		return fallback
	}
	return v
}

func parseDaysWithDefault(raw string, fallback int) int {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
