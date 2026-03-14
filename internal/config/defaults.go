package config

// DefaultSettings defines the default configuration values
var DefaultSettings = map[string]string{
    // Pomodoro
    "pomodoro_work_duration":        "25",      // minutes
    "pomodoro_short_break":          "5",       // minutes
    "pomodoro_long_break":           "15",      // minutes
    "pomodoro_long_break_interval":  "4",       // long break after 4 pomodoros
    "pomodoro_auto_start_break":     "true",
    "pomodoro_auto_start_work":      "false",
    
    // Blocker
    "blocker_enabled":               "true",
    "blocker_bypass_password":       "",        // Set on first run
    "blocker_bypass_wait_seconds":   "600",     // 10 minutes wait
    "blocker_bypass_duration":       "10",      // 10 minutes access
    
    // Tracker
    "tracker_enabled":               "true",
    "tracker_interval_seconds":      "30",      // Check every 30 seconds
    
    // Notifications
    "notifications_enabled":         "true",
    "notifications_sound":           "true",
    
    // General
    "daemon_port":                   "9876",
    "theme":                         "dark",    // dark, light
}

// DefaultBlockedSites defines sites blocked by default
var DefaultBlockedSites = []string{
    "instagram.com",
    "facebook.com",
    "twitter.com",
    "x.com",
    "tiktok.com",
    "reddit.com",
    "youtube.com",    // Blocked by default, user can whitelist
}

// CategoryRules defines application categories
var CategoryRules = map[string][]string{
    "productive": {
        "Visual Studio Code", "Code", "Xcode", "IntelliJ IDEA", "WebStorm",
        "PyCharm", "GoLand", "Android Studio", "Terminal", "iTerm", "Warp",
        "Figma", "Sketch", "Notion", "Obsidian", "Linear", "Slack", "zoom.us",
        "Microsoft Teams",
    },
    "distracted": {
        "Instagram", "Facebook", "Twitter", "TikTok", "Reddit", "Netflix",
        "YouTube", "Twitch", "Discord",
    },
    // "neutral" = everything else (Finder, Mail, Calendar, etc.)
}

// BrowserDistractedPatterns defines window title patterns for distracted browsing
var BrowserDistractedPatterns = []string{
    "YouTube", "Instagram", "Facebook", "Twitter", "Reddit", "TikTok", "Netflix", "Twitch",
}

// BrowserProductivePatterns defines window title patterns for productive browsing
var BrowserProductivePatterns = []string{
    "GitHub", "GitLab", "Stack Overflow", "Documentation", "Docs", "MDN",
    "Dev.to", "Medium", "Notion", "Linear", "Jira", "Confluence",
}
