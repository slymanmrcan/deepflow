//go:build !darwin

package tracker

import "time"

func isUserIdle(_ time.Duration) (bool, error) {
	return false, nil
}
