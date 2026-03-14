//go:build !unix

package platform

// WarnIfNotRoot is a no-op on non-unix platforms.
func WarnIfNotRoot() {}

// IsElevated reports whether the process runs with elevated privileges.
func IsElevated() bool { return false }
