//go:build !darwin

package config

import "os"

func appBaseDir() (string, error) {
	return os.UserConfigDir()
}
