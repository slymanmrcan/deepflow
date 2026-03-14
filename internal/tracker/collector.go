package tracker

import (
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/user/deepflow/internal/database"
	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
	mu sync.RWMutex
	// collectorInterval controls how often activity snapshots are taken.
	collectorInterval time.Duration
	lastCollectErr    string
	lastCollectErrAt  time.Time
}

const (
	mergeWindow       = 20 * time.Second
	userIdleThreshold = 60 * time.Second
)

func NewService(db *gorm.DB) *Service {
	return &Service{
		DB:                db,
		collectorInterval: 10 * time.Second,
	}
}

// GetCurrentWindow returns the currently active window (for debugging)
func (s *Service) GetCurrentWindow() (*ActiveWindow, error) {
	return GetActiveWindow()
}

// StartCollector begins the data collection loop
func (s *Service) StartCollector() {
	go func() {
		for {
			time.Sleep(s.getInterval())
			if err := s.CollectNow(); err != nil {
				s.logCollectError(err)
			}
		}
	}()
}

func (s *Service) SetIntervalSeconds(seconds int) {
	if seconds < 5 {
		seconds = 5
	}
	if seconds > 300 {
		seconds = 300
	}

	s.mu.Lock()
	s.collectorInterval = time.Duration(seconds) * time.Second
	s.mu.Unlock()
}

func (s *Service) GetIntervalSeconds() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return int(s.collectorInterval / time.Second)
}

func (s *Service) getInterval() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.collectorInterval
}

// CollectNow captures current activity and saves it
func (s *Service) CollectNow() error {
	idle, idleErr := isUserIdle(userIdleThreshold)
	if idleErr != nil {
		log.Printf("Idle check failed: %v", idleErr)
	} else if idle {
		return nil
	}

	window, err := GetActiveWindow()
	if err != nil {
		if errors.Is(err, ErrUnsupported) {
			return nil
		}
		return err
	}
	if strings.TrimSpace(window.AppName) == "" &&
		strings.TrimSpace(window.BundleID) == "" &&
		strings.TrimSpace(window.WindowTitle) == "" {
		// No active GUI context (or permissions missing); skip noisy "Unknown" rows.
		return nil
	}

	// Always improve app name from bundle ID
	appName := NormalizeAppName(window.BundleID, window.AppName)
	intervalSeconds := s.GetIntervalSeconds()
	if intervalSeconds <= 0 {
		intervalSeconds = 10
	}

	windowTitle, category := enrichTitleAndCategory(appName, window.WindowTitle, window.URL)

	// Check if the last activity is the same to merge
	var lastActivity database.Activity
	err = s.DB.Order("created_at desc").First(&lastActivity).Error

	if err == nil && lastActivity.AppName == appName && lastActivity.WindowTitle == windowTitle {
		lastSeenAt := lastActivity.StartedAt
		if lastActivity.EndedAt != nil {
			lastSeenAt = *lastActivity.EndedAt
		}
		if time.Since(lastSeenAt) > mergeWindow {
			// Keep entries separate when there is a long gap.
			goto createNew
		}

		// Update existing with current collector interval.
		lastActivity.DurationSeconds += intervalSeconds
		now := time.Now()
		lastActivity.EndedAt = &now
		return s.DB.Save(&lastActivity).Error
	}

	// Create new
createNew:
	newActivity := database.Activity{
		AppName:         appName,
		AppBundleID:     window.BundleID,
		WindowTitle:     windowTitle,
		Category:        category,
		DurationSeconds: intervalSeconds,
		StartedAt:       time.Now(),
		EndedAt:         nil, // Still active
	}
	return s.DB.Create(&newActivity).Error
}

func (s *Service) logCollectError(err error) {
	if err == nil {
		return
	}
	msg := err.Error()
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	if msg == s.lastCollectErr && now.Sub(s.lastCollectErrAt) < time.Minute {
		return
	}
	s.lastCollectErr = msg
	s.lastCollectErrAt = now
	log.Printf("Error collecting activity: %v", err)
}

func enrichTitleAndCategory(appName, windowTitle, pageURL string) (string, string) {
	title := strings.TrimSpace(windowTitle)
	category := Categorize(appName, title)

	u := strings.ToLower(strings.TrimSpace(pageURL))
	if u == "" {
		return title, category
	}

	setCanonical := func(canonical string, cat string) {
		lowerTitle := strings.ToLower(title)
		if title == "" {
			title = canonical
		} else if !strings.Contains(lowerTitle, strings.ToLower(canonical)) {
			title = title + " - " + canonical
		}
		category = cat
	}

	switch {
	case strings.Contains(u, "youtube.com") || strings.Contains(u, "youtu.be"):
		setCanonical("YouTube", "distracted")
	case strings.Contains(u, "x.com") || strings.Contains(u, "twitter.com"):
		setCanonical("X", "distracted")
	case strings.Contains(u, "chatgpt.com") || strings.Contains(u, "chat.openai.com"):
		setCanonical("ChatGPT", "productive")
	}

	return title, category
}

// NormalizeLegacyAppNames updates previously saved generic app labels
// (Electron, Python, java, Unknown) using their bundle IDs.
func (s *Service) NormalizeLegacyAppNames() (int64, error) {
	var activities []database.Activity
	if err := s.DB.
		Where("app_bundle_id <> ''").
		Where("lower(app_name) IN ?", []string{"electron", "python", "java", "unknown"}).
		Find(&activities).Error; err != nil {
		return 0, err
	}

	var updated int64
	for _, activity := range activities {
		normalized := NormalizeAppName(activity.AppBundleID, activity.AppName)
		if normalized == "" || normalized == activity.AppName {
			continue
		}

		if err := s.DB.Model(&database.Activity{}).
			Where("id = ?", activity.ID).
			Update("app_name", normalized).Error; err != nil {
			return updated, err
		}
		updated++
	}

	return updated, nil
}

// extractAppNameFromBundleID converts bundle ID to readable app name
// If originalName is meaningful, use it; otherwise extract from bundle ID
func NormalizeAppName(bundleID, originalName string) string {
	if bundleID == "" {
		if originalName != "" {
			return originalName
		}
		return "Unknown"
	}

	// Check special cases first
	switch bundleID {
	case "dev.kiro.desktop":
		return "Kiro"
	case "com.brave.Browser":
		return "Brave Browser"
	case "com.google.Chrome":
		return "Google Chrome"
	case "com.apple.Safari":
		return "Safari"
	case "org.mozilla.firefox":
		return "Firefox"
	case "com.microsoft.edgemac":
		return "Microsoft Edge"
	case "com.microsoft.VSCode":
		return "VS Code"
	case "com.github.atom":
		return "Atom"
	case "com.sublimetext.3", "com.sublimetext.4":
		return "Sublime Text"
	case "com.todesktop.230313mzl4w4u92":
		return "Cursor"
	case "dev.zed.Zed":
		return "Zed"
	case "com.jetbrains.intellij":
		return "IntelliJ IDEA"
	case "com.jetbrains.pycharm":
		return "PyCharm"
	case "com.jetbrains.goland":
		return "GoLand"
	case "com.jetbrains.webstorm":
		return "WebStorm"
	case "com.jetbrains.PhpStorm":
		return "PhpStorm"
	case "com.jetbrains.CLion":
		return "CLion"
	case "com.jetbrains.rider":
		return "Rider"
	case "com.apple.Terminal":
		return "Terminal"
	case "com.googlecode.iterm2":
		return "iTerm2"
	case "dev.warp.Warp-Stable":
		return "Warp"
	case "com.tinyspeck.slackmacgap":
		return "Slack"
	case "us.zoom.xos":
		return "Zoom"
	case "com.microsoft.teams", "com.microsoft.teams2":
		return "Microsoft Teams"
	case "com.figma.Desktop":
		return "Figma"
	case "com.bohemiancoding.sketch3":
		return "Sketch"
	case "com.docker.docker":
		return "Docker"
	case "com.postmanlabs.mac":
		return "Postman"
	case "com.apple.finder":
		return "Finder"
	case "com.apple.mail":
		return "Mail"
	case "com.apple.iCal":
		return "Calendar"
	case "com.notion.id":
		return "Notion"
	case "md.obsidian":
		return "Obsidian"
	case "com.spotify.client":
		return "Spotify"
	case "com.discord.Discord":
		return "Discord"
	}

	// If original name is not generic, use it
	if originalName != "" && !isGenericAppName(originalName) {
		return originalName
	}

	// Extract from bundle ID
	parts := strings.Split(bundleID, ".")
	if len(parts) == 0 {
		return bundleID
	}

	// Get the last part (usually the app name)
	appName := parts[len(parts)-1]

	// Capitalize first letter
	if len(appName) > 0 {
		appName = strings.ToUpper(appName[:1]) + appName[1:]
	}

	return appName
}

func isGenericAppName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "electron", "python", "java", "unknown":
		return true
	default:
		return false
	}
}
