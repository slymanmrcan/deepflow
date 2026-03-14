package blocker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateBlockedHosts_AddsAndRemovesBlock(t *testing.T) {
	tempDir := t.TempDir()
	tempHosts := filepath.Join(tempDir, "hosts")
	initial := "127.0.0.1 localhost\n# test line\n"
	if err := os.WriteFile(tempHosts, []byte(initial), 0644); err != nil {
		t.Fatalf("write temp hosts: %v", err)
	}

	prev := hostsPath
	SetHostsPath(tempHosts)
	t.Cleanup(func() {
		SetHostsPath(prev)
	})

	if err := UpdateBlockedHosts([]string{"example.com"}); err != nil {
		t.Fatalf("UpdateBlockedHosts add: %v", err)
	}
	content, err := os.ReadFile(tempHosts)
	if err != nil {
		t.Fatalf("read temp hosts: %v", err)
	}
	text := string(content)
	if !strings.Contains(text, markerStart) || !strings.Contains(text, markerEnd) {
		t.Fatalf("expected DeepFlow markers in hosts file")
	}
	if !strings.Contains(text, "127.0.0.1 example.com") {
		t.Fatalf("expected domain entry for example.com")
	}
	if !strings.Contains(text, "127.0.0.1 www.example.com") {
		t.Fatalf("expected domain entry for www.example.com")
	}

	if err := UpdateBlockedHosts(nil); err != nil {
		t.Fatalf("UpdateBlockedHosts remove: %v", err)
	}
	content, err = os.ReadFile(tempHosts)
	if err != nil {
		t.Fatalf("read temp hosts after remove: %v", err)
	}
	text = string(content)
	if strings.Contains(text, markerStart) || strings.Contains(text, markerEnd) {
		t.Fatalf("expected DeepFlow markers to be removed")
	}
	if !strings.Contains(text, "127.0.0.1 localhost") {
		t.Fatalf("expected original hosts content preserved")
	}
}
