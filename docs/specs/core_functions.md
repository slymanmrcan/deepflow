# Core Functions Specification

## Active Window Detection (AppleScript)
File: `internal/tracker/macos.go` (darwin build; non-darwin stub in `internal/tracker/macos_stub.go`)

```go
package tracker

import (
    "fmt"
    "os/exec"
    "strings"
)

type ActiveWindow struct {
    AppName     string
    BundleID    string
    WindowTitle string
}

func GetActiveWindow() (*ActiveWindow, error) {
    script := `
    tell application "System Events"
        set frontApp to first application process whose frontmost is true
        set appName to name of frontApp
        set bundleID to bundle identifier of frontApp
    end tell
    
    try
        tell application appName
            set windowTitle to name of front window
        end tell
    on error
        set windowTitle to ""
    end try
    
    return appName & "|" & bundleID & "|" & windowTitle
    `
    
    cmd := exec.Command("osascript", "-e", script)
    output, err := cmd.Output()
    if err != nil {
        return nil, err
    }
    
    parts := strings.Split(strings.TrimSpace(string(output)), "|")
    if len(parts) < 3 {
        return nil, fmt.Errorf("unexpected output format")
    }
    
    return &ActiveWindow{
        AppName:     parts[0],
        BundleID:    parts[1],
        WindowTitle: parts[2],
    }, nil
}
```

## macOS Notifications
File: `internal/notifications/notifications.go` (darwin build; non-darwin stub in `internal/notifications/notifications_stub.go`)

```go
package notifications

import (
    "fmt"
    "os/exec"
    "strings"
)

// SendNotification displays a macOS system notification
func SendNotification(title, message string) error {
    // Simple escaping for AppleScript strings
    title = strings.ReplaceAll(title, "\"", "\\\"")
    message = strings.ReplaceAll(message, "\"", "\\\"")

    script := fmt.Sprintf(`display notification "%s" with title "%s"`, message, title)
    cmd := exec.Command("osascript", "-e", script)
    return cmd.Run()
}
```

## Hosts File Management
File: `internal/blocker/hosts.go`

```go
package blocker

import (
    "fmt"
    "os"
    "strings"
)

var (
    hostsPath     = defaultHostsPath()
)

const (
    markerStart   = "# >>> DEEPFLOW BLOCK START <<<"
    markerEnd     = "# >>> DEEPFLOW BLOCK END <<<"
    blockIP       = "127.0.0.1"
)

// BackupHosts creates a backup before modification
func BackupHosts() error {
    backupPath := hostsPath + ".deepflow.backup"
    input, err := os.ReadFile(hostsPath)
    if err != nil {
        return err
    }
    return os.WriteFile(backupPath, input, 0644)
}

// RestoreHosts restores from backup
func RestoreHosts() error {
    backupPath := hostsPath + ".deepflow.backup"
    input, err := os.ReadFile(backupPath)
    if err != nil {
        return err
    }
    return os.WriteFile(hostsPath, input, 0644)
}

// UpdateBlockedHosts updates the hosts file with blocked domains
func UpdateBlockedHosts(domains []string) error {
    // 1. Read current hosts file
    content, err := os.ReadFile(hostsPath)
    if err != nil {
        return err
    }
    
    // 2. Remove existing DeepFlow block
    lines := strings.Split(string(content), "\n")
    var newLines []string
    inBlock := false
    
    for _, line := range lines {
        if strings.Contains(line, markerStart) {
            inBlock = true
            continue
        }
        if strings.Contains(line, markerEnd) {
            inBlock = false
            continue
        }
        if !inBlock {
            newLines = append(newLines, line)
        }
    }
    
    // 3. Add new block section
    newLines = append(newLines, "")
    newLines = append(newLines, markerStart)
    for _, domain := range domains {
        newLines = append(newLines, fmt.Sprintf("%s %s", blockIP, domain))
        newLines = append(newLines, fmt.Sprintf("%s www.%s", blockIP, domain))
    }
    newLines = append(newLines, markerEnd)
    
    // 4. Write back
    return os.WriteFile(hostsPath, []byte(strings.Join(newLines, "\n")), 0644)
}
```

## Privilege Management
File: `internal/platform/privileges_unix.go`

On unix platforms the daemon logs a warning when not running with elevated
privileges (required for editing the hosts file). On non-unix platforms this
check is a no-op and OS-specific privilege handling is TBD.
