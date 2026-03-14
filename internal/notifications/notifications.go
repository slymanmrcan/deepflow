//go:build darwin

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
