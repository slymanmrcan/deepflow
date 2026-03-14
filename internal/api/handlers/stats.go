package handlers

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/user/deepflow/internal/database"
	"github.com/user/deepflow/internal/tracker"
)

var TrackerService *tracker.Service
var notificationBadgeRe = regexp.MustCompile(`^\(\d+\)\s*`)

// GetDailyStats returns stats for a specific day (default: today)
func GetDailyStats(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	period := strings.ToLower(strings.TrimSpace(c.Query("period")))
	if period == "" {
		period = "day"
	}

	var refDate time.Time
	var err error
	if dateStr == "" {
		refDate = time.Now().In(time.Local)
		dateStr = refDate.Format("2006-01-02")
	} else {
		refDate, err = parseDateLocal(dateStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid date format (use YYYY-MM-DD)",
			})
		}
	}

	startOfDay, endOfDay := statsRange(refDate, period)

	var activities []database.Activity
	if err := database.DB.Where("started_at >= ? AND started_at < ?", startOfDay, endOfDay).Find(&activities).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch activities",
		})
	}

	// Aggregate stats
	stats := map[string]int{
		"productive": 0,
		"distracted": 0,
		"neutral":    0,
		"total":      0,
	}

	appUsage := make(map[string]int)
	titleUsage := make(map[string]int)

	for _, a := range activities {
		stats[a.Category] += a.DurationSeconds
		stats["total"] += a.DurationSeconds
		appUsage[a.AppName] += a.DurationSeconds
		key := normalizeTitleForSummary(a.AppName, a.WindowTitle)
		titleUsage[key] += a.DurationSeconds
	}

	return c.JSON(fiber.Map{
		"date":        dateStr,
		"period":      period,
		"start_date":  startOfDay.Format("2006-01-02"),
		"end_date":    endOfDay.Add(-time.Second).Format("2006-01-02"),
		"summary":     stats,
		"app_usage":   appUsage,
		"title_usage": titleUsage,
		"activities":  activities,
	})
}

// GetActivities returns detailed activity timeline
func GetActivities(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	startOfDay, err := parseDateLocal(dateStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format (use YYYY-MM-DD)",
		})
	}
	endOfDay := startOfDay.Add(24 * time.Hour)

	page := parsePositiveInt(c.Query("page"), 1)
	pageSize := parsePositiveInt(c.Query("page_size"), 10)
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	search := strings.TrimSpace(c.Query("q"))
	category := strings.TrimSpace(c.Query("category"))
	sort := strings.TrimSpace(c.Query("sort"))
	if sort == "" {
		sort = "recent"
	}

	baseQuery := database.DB.Model(&database.Activity{}).
		Where("started_at >= ? AND started_at < ?", startOfDay, endOfDay)

	if category == "productive" || category == "distracted" || category == "neutral" {
		baseQuery = baseQuery.Where("category = ?", category)
	}

	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		baseQuery = baseQuery.Where(
			"LOWER(app_name) LIKE ? OR LOWER(window_title) LIKE ?",
			like,
			like,
		)
	}

	var total int64
	if err := baseQuery.
		Count(&total).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not count activities",
		})
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
		offset = (page - 1) * pageSize
	}

	var activities []database.Activity
	dataQuery := database.DB.Where("started_at >= ? AND started_at < ?", startOfDay, endOfDay)

	if category == "productive" || category == "distracted" || category == "neutral" {
		dataQuery = dataQuery.Where("category = ?", category)
	}
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		dataQuery = dataQuery.Where(
			"LOWER(app_name) LIKE ? OR LOWER(window_title) LIKE ?",
			like,
			like,
		)
	}

	orderBy := "started_at DESC"
	if sort == "duration" {
		orderBy = "duration_seconds DESC, started_at DESC"
	}

	if err := dataQuery.
		Order(orderBy).
		Offset(offset).
		Limit(pageSize).
		Find(&activities).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch activities",
		})
	}

	return c.JSON(fiber.Map{
		"date":        dateStr,
		"activities":  activities,
		"page":        page,
		"page_size":   pageSize,
		"total":       total,
		"total_pages": totalPages,
	})
}

// ExportActivitiesJSON exports activities as downloadable JSON
func ExportActivitiesJSON(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	startOfDay, err := parseDateLocal(dateStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format (use YYYY-MM-DD)",
		})
	}
	endOfDay := startOfDay.Add(24 * time.Hour)

	var activities []database.Activity
	if err := database.DB.Where("started_at >= ? AND started_at < ?", startOfDay, endOfDay).
		Order("started_at DESC").
		Find(&activities).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch activities",
		})
	}

	// Get stats
	stats := map[string]interface{}{
		"date": dateStr,
		"summary": map[string]int{
			"productive": 0,
			"distracted": 0,
			"neutral":    0,
			"total":      0,
		},
		"app_usage":  make(map[string]int),
		"activities": activities,
	}

	for _, a := range activities {
		summary := stats["summary"].(map[string]int)
		summary[a.Category] += a.DurationSeconds
		summary["total"] += a.DurationSeconds

		appUsage := stats["app_usage"].(map[string]int)
		appUsage[a.AppName] += a.DurationSeconds
	}

	c.Set("Content-Type", "application/json")
	c.Set("Content-Disposition", "attachment; filename=deepflow-"+dateStr+".json")
	return c.JSON(stats)
}

// GetCurrentActivity returns what's being tracked right now (debug)
func GetCurrentActivity(c *fiber.Ctx) error {
	if TrackerService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Tracker service not initialized",
		})
	}

	window, err := TrackerService.GetCurrentWindow()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"app_name":           window.AppName,
		"bundle_id":          window.BundleID,
		"window_title":       window.WindowTitle,
		"url":                window.URL,
		"url_capture_status": window.URLCaptureStatus,
		"url_capture_reason": window.URLCaptureReason,
		"timestamp":          time.Now(),
	})
}

func parseDateLocal(dateStr string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", dateStr, time.Local)
}

func parsePositiveInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func statsRange(ref time.Time, period string) (time.Time, time.Time) {
	dayStart := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, time.Local)
	if period == "week" {
		weekday := int(dayStart.Weekday())
		// Monday as week start; convert Sunday (0) to 6.
		offset := (weekday + 6) % 7
		weekStart := dayStart.AddDate(0, 0, -offset)
		return weekStart, weekStart.AddDate(0, 0, 7)
	}
	return dayStart, dayStart.AddDate(0, 0, 1)
}

func normalizeTitleForSummary(appName, windowTitle string) string {
	title := strings.TrimSpace(windowTitle)
	if title == "" {
		return normalizeByAppName(appName)
	}
	title = notificationBadgeRe.ReplaceAllString(title, "")

	suffixes := []string{
		" - Brave Browser",
		" - Google Chrome",
		" - Safari",
		" - Mozilla Firefox",
		" - Microsoft Edge",
	}
	for _, suffix := range suffixes {
		title = strings.TrimSuffix(title, suffix)
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return normalizeByAppName(appName)
	}

	if isXTitle(title) {
		return "X (Twitter)"
	}
	if isYouTubeTitle(title) {
		return "YouTube"
	}
	if isChatGPTTitle(title) {
		return "ChatGPT"
	}

	return title
}

func isXTitle(title string) bool {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "x" || lower == "twitter" {
		return true
	}
	if strings.HasPrefix(lower, "x'te ") || strings.HasPrefix(lower, "x’te ") {
		return true
	}
	if strings.HasPrefix(lower, "x'ta ") || strings.HasPrefix(lower, "x’ta ") {
		return true
	}

	xMarkers := []string{
		" / x",
		" - x",
		" | x",
		" on x",
		"x.com",
		"twitter.com",
		" twitter ",
	}
	for _, marker := range xMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func isYouTubeTitle(title string) bool {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "youtube" {
		return true
	}
	ytMarkers := []string{
		"youtube.com",
		" - youtube",
		" / youtube",
		" | youtube",
		" youtube ",
		"- youtube",
	}
	for _, marker := range ytMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func isChatGPTTitle(title string) bool {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "chatgpt" {
		return true
	}
	chatGPTMarkers := []string{
		"chatgpt",
		"chatgpt.com",
		"chat.openai.com",
		" - chatgpt",
		" | chatgpt",
	}
	for _, marker := range chatGPTMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func normalizeByAppName(appName string) string {
	lower := strings.ToLower(strings.TrimSpace(appName))
	switch {
	case strings.Contains(lower, "chatgpt"):
		return "ChatGPT"
	case strings.Contains(lower, "youtube"):
		return "YouTube"
	case strings.Contains(lower, "twitter"), strings.Contains(lower, "x"):
		return "X (Twitter)"
	default:
		return appName
	}
}
