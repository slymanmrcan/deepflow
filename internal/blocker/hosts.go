package blocker

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var (
	hostsPath = defaultHostsPath()

	// ErrHostsPermissionDenied indicates missing privileges for hosts-file writes.
	ErrHostsPermissionDenied = errors.New("hosts file update requires elevated privileges")
)

const (
	markerStart = "# >>> DEEPFLOW BLOCK START <<<"
	markerEnd   = "# >>> DEEPFLOW BLOCK END <<<"
	blockIP     = "127.0.0.1"
)

// SetHostsPath sets the path to the hosts file (for testing purposes)
func SetHostsPath(path string) {
	hostsPath = path
}

// BackupHosts creates a backup before modification
func BackupHosts() error {
	backupPath := hostsPath + ".deepflow.backup"
	input, err := os.ReadFile(hostsPath)
	if err != nil {
		return mapHostsPermissionError(err)
	}
	return mapHostsPermissionError(os.WriteFile(backupPath, input, 0644))
}

// RestoreHosts restores from backup
func RestoreHosts() error {
	backupPath := hostsPath + ".deepflow.backup"
	input, err := os.ReadFile(backupPath)
	if err != nil {
		return mapHostsPermissionError(err)
	}
	return mapHostsPermissionError(os.WriteFile(hostsPath, input, 0644))
}

// UpdateBlockedHosts updates the hosts file with blocked domains
func UpdateBlockedHosts(domains []string) error {
	// 1. Read current hosts file
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return mapHostsPermissionError(err)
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

	// Remove trailing empty lines to avoid accumulation
	for len(newLines) > 0 && newLines[len(newLines)-1] == "" {
		newLines = newLines[:len(newLines)-1]
	}

	// 3. Add new block section
	if len(domains) > 0 {
		newLines = append(newLines, "")
		newLines = append(newLines, markerStart)
		for _, domain := range domains {
			// Block both IPv4 and IPv6
			newLines = append(newLines, fmt.Sprintf("%s %s", blockIP, domain))
			newLines = append(newLines, fmt.Sprintf("%s www.%s", blockIP, domain))
			newLines = append(newLines, fmt.Sprintf("::1 %s", domain))
			newLines = append(newLines, fmt.Sprintf("::1 www.%s", domain))
		}
		newLines = append(newLines, markerEnd)
		newLines = append(newLines, "")
	}

	// 4. Write back
	return mapHostsPermissionError(os.WriteFile(hostsPath, []byte(strings.Join(newLines, "\n")), 0644))
}

func mapHostsPermissionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, os.ErrPermission) || os.IsPermission(err) {
		return fmt.Errorf("%w: %v", ErrHostsPermissionDenied, err)
	}
	return err
}
