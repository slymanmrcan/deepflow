//go:build !darwin

package notifications

import "errors"

// SendNotification is a no-op on unsupported platforms.
func SendNotification(title, message string) error {
	_ = title
	_ = message
	return errors.New("notifications are not supported on this platform")
}
