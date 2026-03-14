package api

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/user/deepflow/internal/api/handlers"
	"github.com/user/deepflow/internal/api/middleware"
	"github.com/user/deepflow/internal/blocker"
	"github.com/user/deepflow/internal/config"
	"github.com/user/deepflow/internal/database"
	"github.com/user/deepflow/internal/pomodoro"
	"github.com/user/deepflow/internal/tracker"
)

// StartServer starts the Fiber HTTP server
func StartServer(cfg *config.Config) {
	app := fiber.New(fiber.Config{
		AppName: "DeepFlow Daemon",
	})

	// Initialize Services
	handlers.BlockerService = blocker.NewService(database.DB)
	handlers.BlockerService.StartScheduler()

	handlers.TrackerService = tracker.NewService(database.DB)
	if interval, err := loadTrackerIntervalSetting(); err != nil {
		log.Printf("Failed to load tracker interval setting: %v", err)
	} else if interval > 0 {
		handlers.TrackerService.SetIntervalSeconds(interval)
		log.Printf("Tracker interval set to %ds", interval)
	}
	if updated, err := handlers.TrackerService.NormalizeLegacyAppNames(); err != nil {
		log.Printf("Failed to normalize legacy app names: %v", err)
	} else if updated > 0 {
		log.Printf("Normalized %d legacy activity app names", updated)
	}
	handlers.TrackerService.StartCollector()

	handlers.PomodoroService = pomodoro.NewService()
	handlers.BlockerService.SetPomodoroService(handlers.PomodoroService)

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())
	app.Use(middleware.APIKey(cfg.APIToken))

	// API Routes
	setupRoutes(app)

	// Serve static files
	log.Println("Serving web files from ./web/dist")
	app.Static("/", "./web/dist")

	// Start server
	log.Printf("Starting server on port %s...", cfg.Port)
	log.Printf("Web UI available at http://localhost:%s", cfg.Port)
	log.Fatal(app.Listen(fmt.Sprintf(":%s", cfg.Port)))
}

func setupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// System endpoints
	api.Get("/status", handlers.GetStatus)
	api.Get("/health", handlers.GetHealth)

	// Blocker endpoints
	blocker := api.Group("/blocker")
	blocker.Get("/", handlers.ListBlockedSites)
	blocker.Post("/", handlers.AddBlockedSite)
	blocker.Delete("/:id", handlers.RemoveBlockedSite)
	blocker.Post("/:id/bypass", handlers.BypassBlockedSite)
	blocker.Post("/:id/toggle", handlers.ToggleBlockedSite)

	// Stats endpoints
	stats := api.Group("/stats")
	stats.Get("/", handlers.GetDailyStats)
	stats.Get("/activities", handlers.GetActivities)
	stats.Get("/export", handlers.ExportActivitiesJSON)
	stats.Get("/current", handlers.GetCurrentActivity)

	// Pomodoro endpoints
	pomodoro := api.Group("/pomodoro")
	pomodoro.Get("/status", handlers.GetPomodoroStatus)
	pomodoro.Post("/start", handlers.StartPomodoro)
	pomodoro.Post("/stop", handlers.StopPomodoro)

	// Settings endpoints
	settings := api.Group("/settings")
	settings.Get("/", handlers.GetAppSettings)
	settings.Put("/", handlers.UpdateAppSettings)
	settings.Post("/reset-activities", handlers.ResetActivityData)
	settings.Post("/purge-activities", handlers.PurgeOldActivityData)
	settings.Post("/vacuum", handlers.VacuumDatabase)
}

func loadTrackerIntervalSetting() (int, error) {
	row := database.DB.Raw("SELECT value FROM settings WHERE key = ? LIMIT 1", "tracker_interval_seconds").Row()
	var value sql.NullString
	if err := row.Scan(&value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	if !value.Valid || value.String == "" {
		return 0, nil
	}

	seconds, convErr := strconv.Atoi(value.String)
	if convErr != nil {
		return 0, convErr
	}
	return seconds, nil
}
