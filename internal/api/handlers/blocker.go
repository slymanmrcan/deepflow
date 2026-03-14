package handlers

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/user/deepflow/internal/blocker"
	"github.com/user/deepflow/internal/database"
	"github.com/user/deepflow/internal/platform"
)

var BlockerService *blocker.Service

// ListBlockedSites returns all blocked sites
func ListBlockedSites(c *fiber.Ctx) error {
	var sites []database.BlockedSite
	result := database.DB.Find(&sites)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch blocked sites",
		})
	}
	return c.JSON(sites)
}

// AddBlockedSite adds a new site to the block list
func AddBlockedSite(c *fiber.Ctx) error {
	if err := requireBlockerPrivileges(c); err != nil {
		return err
	}

	type Request struct {
		Domain       string          `json:"domain"`
		ScheduleType string          `json:"schedule_type"` // 'always', 'scheduled'
		ScheduleData json.RawMessage `json:"schedule_data"` // Optional JSON
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Domain is required",
		})
	}

	// Clean domain: remove http://, https://, www., trailing slashes
	domain := req.Domain
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "www.")
	domain = strings.TrimSuffix(domain, "/")
	domain = strings.Split(domain, "/")[0] // Remove any path
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Domain is required",
		})
	}

	site := database.BlockedSite{
		Domain:       domain,
		IsActive:     true,
		ScheduleType: req.ScheduleType,
	}

	if site.ScheduleType == "" {
		site.ScheduleType = "always"
	}

	if len(req.ScheduleData) > 0 {
		site.ScheduleData = string(req.ScheduleData)
	}

	// Save to DB
	if err := database.DB.Create(&site).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not save blocked site",
		})
	}

	// Sync hosts file
	if err := BlockerService.SyncHosts(); err != nil {
		rollbackErr := database.DB.Delete(&database.BlockedSite{}, "id = ?", site.ID).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message":         "Failed to update hosts file; database change reverted",
			"error":           err.Error(),
			"rollback_failed": rollbackErr != nil,
			"rollback_error":  errorText(rollbackErr),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(site)
}

// RemoveBlockedSite removes a site from the block list
func RemoveBlockedSite(c *fiber.Ctx) error {
	if err := requireBlockerPrivileges(c); err != nil {
		return err
	}

	id := c.Params("id")

	var site database.BlockedSite
	if err := database.DB.First(&site, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Site not found",
		})
	}

	// Delete from DB
	result := database.DB.Delete(&database.BlockedSite{}, "id = ?", id)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete blocked site",
		})
	}

	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Site not found",
		})
	}

	// Sync hosts file
	if err := BlockerService.SyncHosts(); err != nil {
		rollbackErr := database.DB.Create(&site).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message":         "Failed to update hosts file; database change reverted",
			"error":           err.Error(),
			"rollback_failed": rollbackErr != nil,
			"rollback_error":  errorText(rollbackErr),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Site removed successfully",
	})
}

// BypassBlockedSite allows temporary access to a blocked site
func BypassBlockedSite(c *fiber.Ctx) error {
	if err := requireBlockerPrivileges(c); err != nil {
		return err
	}

	id := c.Params("id")
	type Request struct {
		DurationMinutes int `json:"duration_minutes"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 10 // Default
	}

	var site database.BlockedSite
	if err := database.DB.First(&site, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Site not found",
		})
	}

	bypassUntil := time.Now().Add(time.Duration(req.DurationMinutes) * time.Minute)
	prevBypass := cloneTime(site.BypassUntil)
	site.BypassUntil = &bypassUntil

	if err := database.DB.Save(&site).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update bypass duration",
		})
	}

	// Sync hosts (should unblock this site)
	if err := BlockerService.SyncHosts(); err != nil {
		site.BypassUntil = prevBypass
		rollbackErr := database.DB.Save(&site).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message":         "Failed to update hosts file; database change reverted",
			"error":           err.Error(),
			"rollback_failed": rollbackErr != nil,
			"rollback_error":  errorText(rollbackErr),
		})
	}

	return c.JSON(fiber.Map{
		"message":      "Bypass active",
		"bypass_until": bypassUntil,
	})
}

// ToggleBlockedSite toggles the active status of a blocked site
func ToggleBlockedSite(c *fiber.Ctx) error {
	if err := requireBlockerPrivileges(c); err != nil {
		return err
	}

	id := c.Params("id")

	var site database.BlockedSite
	if err := database.DB.First(&site, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Site not found",
		})
	}

	// Toggle active status
	originalActive := site.IsActive
	site.IsActive = !site.IsActive

	if err := database.DB.Save(&site).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not update site status",
		})
	}

	// Sync hosts file
	if err := BlockerService.SyncHosts(); err != nil {
		site.IsActive = originalActive
		rollbackErr := database.DB.Save(&site).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message":         "Failed to update hosts file; database change reverted",
			"error":           err.Error(),
			"rollback_failed": rollbackErr != nil,
			"rollback_error":  errorText(rollbackErr),
		})
	}

	return c.JSON(fiber.Map{
		"message":   "Site status toggled",
		"is_active": site.IsActive,
		"site":      site,
	})
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func requireBlockerPrivileges(c *fiber.Ctx) error {
	if platform.IsElevated() {
		return nil
	}
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"error": "Blocker ayarlari icin daemon root yetkisiyle calismali",
		"hint":  "Daemon'i make up-root ile baslatin",
	})
}
