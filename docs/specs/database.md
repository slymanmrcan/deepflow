# Database Schema & Defaults

## 🗄️ Database Schema
File: `~/Library/Application Support/DeepFlow/deepflow.db`

```sql
-- Activity Logs
CREATE TABLE activities (
    id TEXT PRIMARY KEY,                          -- UUID
    app_name TEXT NOT NULL,                       -- "Brave Browser", "Visual Studio Code"
    app_bundle_id TEXT,                           -- "com.brave.Browser"
    window_title TEXT,                            -- "GitHub - DeepFlow" or "YouTube - Music"
    category TEXT DEFAULT 'neutral',              -- 'productive', 'distracted', 'neutral'
    duration_seconds INTEGER DEFAULT 0,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_activities_started_at ON activities(started_at);
CREATE INDEX idx_activities_category ON activities(category);

-- Blocked Sites
CREATE TABLE blocked_sites (
    id TEXT PRIMARY KEY,                          -- UUID
    domain TEXT UNIQUE NOT NULL,                  -- "instagram.com"
    include_www BOOLEAN DEFAULT 1,                -- block www.instagram.com too
    is_active BOOLEAN DEFAULT 1,
    schedule_type TEXT DEFAULT 'always',          -- 'always', 'scheduled', 'manual'
    schedule_data TEXT,                           -- JSON: {"days":[1,2,3,4,5],"start":"09:00","end":"18:00"}
    bypass_until DATETIME,                        -- Temporary bypass end time
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_blocked_sites_domain ON blocked_sites(domain);

-- Pomodoro Sessions
CREATE TABLE pomodoro_sessions (
    id TEXT PRIMARY KEY,                          -- UUID
    session_type TEXT DEFAULT 'work',             -- 'work', 'short_break', 'long_break'
    duration_minutes INTEGER NOT NULL,            -- 25, 5, 15
    remaining_seconds INTEGER,                    -- Remaining time (for paused state)
    focus_label TEXT,                             -- "API Development"
    status TEXT DEFAULT 'active',                 -- 'active', 'paused', 'completed', 'cancelled'
    started_at DATETIME NOT NULL,
    paused_at DATETIME,
    completed_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_pomodoro_sessions_status ON pomodoro_sessions(status);
CREATE INDEX idx_pomodoro_sessions_started_at ON pomodoro_sessions(started_at);

-- Settings
CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    description TEXT,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Daily Stats Cache
CREATE TABLE daily_stats (
    date TEXT PRIMARY KEY,                        -- "2024-01-15"
    productive_seconds INTEGER DEFAULT 0,
    distracted_seconds INTEGER DEFAULT 0,
    neutral_seconds INTEGER DEFAULT 0,
    total_pomodoros INTEGER DEFAULT 0,
    completed_pomodoros INTEGER DEFAULT 0,
    total_blocks_triggered INTEGER DEFAULT 0,
    most_used_app TEXT,
    most_distracted_site TEXT,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Bypass Log (Security)
CREATE TABLE bypass_logs (
    id TEXT PRIMARY KEY,
    domain TEXT NOT NULL,
    bypass_type TEXT NOT NULL,                    -- 'password', 'wait'
    duration_minutes INTEGER,
    ip_hash TEXT,                                 -- For security
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## ⚙️ Default Settings (Go)

```go
// internal/config/defaults.go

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

// Default Blocked Sites
var DefaultBlockedSites = []string{
    "instagram.com",
    "facebook.com",
    "twitter.com",
    "x.com",
    "tiktok.com",
    "reddit.com",
    "youtube.com",    // Blocked by default, user can whitelist
}

// Category Rules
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

// Browser Window Title Patterns (Brave, Chrome, Safari, Firefox)
var BrowserDistractedPatterns = []string{
    "YouTube", "Instagram", "Facebook", "Twitter", "Reddit", "TikTok", "Netflix", "Twitch",
}

var BrowserProductivePatterns = []string{
    "GitHub", "GitLab", "Stack Overflow", "Documentation", "Docs", "MDN",
    "Dev.to", "Medium", "Notion", "Linear", "Jira", "Confluence",
}
```
