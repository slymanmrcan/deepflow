//go:build unix

package platform

import (
	"log"
	"os"
)

// WarnIfNotRoot logs a warning when the process lacks privileges required for hosts-file edits.
func WarnIfNotRoot() {
	if !IsElevated() {
		log.Println("WARNING: DeepFlow daemon is NOT running as root. Site blocking features will fail.")
		log.Println("Please run with: sudo ./deepflowd")
	}
}

// IsElevated reports whether the current process has root privileges.
func IsElevated() bool {
	return os.Geteuid() == 0
}
