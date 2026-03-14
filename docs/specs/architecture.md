# DeepFlow Architecture & Structure

## 🎯 Project Summary
DeepFlow is a terminal-based productivity assistant with a cross-platform core. It combines site blocking, activity tracking, and Pomodoro timer features into a single CLI tool. macOS is the primary target for OS-specific integrations.

**Features:**
- 🚫 Site blocking (/etc/hosts based)
- 📊 Activity tracking (app + window title)
- 🍅 Pomodoro timer (customizable durations)
- 📈 Daily/weekly statistics
- 🔐 Bypass system (password + wait time)

**Target:** macOS, Windows, Linux (macOS feature parity first; other platforms may ship with limited OS integrations).

## 📐 Architecture
```text
┌─────────────────────────────────────────────────────┐
│                 DeepFlow System                     │
├─────────────────────────────────────────────────────┤
│   Daemon (Go)               CLI (Go)                │
│   ├── HTTP API  ◄────────── ├── Commands            │
│   ├── SQLite DB             ├── Status Display      │
│   ├── Site Blocker          ├── Block/Unblock       │
│   ├── Activity Tracker      └── Pomodoro Control    │
│   └── Pomodoro Timer                                │
│                                                     │
│   Port: localhost:9876                              │
│   DB: ~/Library/Application Support/DeepFlow/       │
└─────────────────────────────────────────────────────┘
```

## 🛠 Tech Stack
- **Daemon**: Go 1.21+, Fiber (HTTP), SQLite, Cron
- **CLI**: Go (Cobra CLI framework)
- **Database**: SQLite (gorm)
- **Notifications**: macOS native (osascript) with non-macOS stubs

## 📁 Project Structure
```text
deepflow/
├── cmd/
│   ├── deepflow/
│   │   └── main.go           # CLI entry point
│   └── deepflowd/
│       └── main.go           # Daemon entry point
│
├── internal/
│   ├── api/
│   │   ├── server.go         # HTTP server (localhost:9876)
│   │   ├── routes.go         # Route definitions
│   │   ├── handlers/         # Request handlers
│   │   └── middleware/       # Logging, CORS
│   │
│   ├── blocker/
│   │   ├── hosts.go          # /etc/hosts manipulation
│   │   ├── scheduler.go      # Schedule management
│   │   └── bypass.go         # Bypass mechanism
│   │
│   ├── tracker/
│   │   ├── activity.go       # Window tracking logic
│   │   ├── macos.go          # AppleScript integration
│   │   └── collector.go      # Data collection loop
│   │
│   ├── pomodoro/
│   │   └── service.go        # Timer logic
│   │
│   ├── notifications/
│   │   └── notifications.go  # macOS notifications (stubbed elsewhere)
│   │
│   ├── platform/
│   │   └── privileges_*.go   # OS-specific privilege checks
│   │
│   ├── database/
│   │   ├── db.go             # SQLite connection
│   │   └── models.go         # GORM models
│   │
│   ├── config/
│   │   └── config.go         # Configuration management
│   │
│   └── cli/                  # CLI command implementations
│       ├── root.go
│       ├── daemon.go
│       ├── block.go
│       ├── pomodoro.go
│       └── stats.go
│
├── pkg/
│   └── models/               # Shared data models
│
├── scripts/
│   ├── install.sh
│   └── com.deepflow.daemon.plist
│
├── go.mod
└── Makefile
```

## 📦 Dependencies (go.mod)
```go
module github.com/user/deepflow

go 1.21

require (
    // CLI Framework
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.2
    
    // HTTP Server
    github.com/gofiber/fiber/v2 v2.52.0
    
    // Database
    gorm.io/gorm v1.25.5
    gorm.io/driver/sqlite v1.5.4
    
    // Scheduling
    github.com/robfig/cron/v3 v3.0.1
    
    // CLI Output
    github.com/fatih/color v1.16.0
    github.com/olekukonko/tablewriter v0.0.5
    github.com/briandowns/spinner v1.23.0
    
    // Utilities
    github.com/google/uuid v1.5.0
    golang.org/x/crypto v0.18.0
)
```
