//go:build !darwin

package tracker

// GetActiveWindow is not supported on non-macOS platforms.
func GetActiveWindow() (*ActiveWindow, error) {
	return nil, ErrUnsupported
}
