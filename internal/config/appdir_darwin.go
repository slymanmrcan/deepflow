//go:build darwin

package config

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
)

func appBaseDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	current, err := user.Current()
	if err != nil || current.Uid != "0" {
		return configDir, nil
	}

	home, err := consoleUserHomeDir()
	if err != nil || home == "" {
		return configDir, nil
	}

	return filepath.Join(home, "Library", "Application Support"), nil
}

func consoleUserHomeDir() (string, error) {
	info, err := os.Stat("/dev/console")
	if err != nil {
		return "", err
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", nil
	}

	u, err := user.LookupId(strconv.Itoa(int(stat.Uid)))
	if err != nil {
		return "", err
	}

	return u.HomeDir, nil
}
