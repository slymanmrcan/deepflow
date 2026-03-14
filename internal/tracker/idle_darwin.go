//go:build darwin

package tracker

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

var idleRe = regexp.MustCompile(`"HIDIdleTime" = ([0-9]+)`)

func isUserIdle(threshold time.Duration) (bool, error) {
	out, err := exec.Command("ioreg", "-c", "IOHIDSystem").Output()
	if err != nil {
		return false, err
	}

	match := idleRe.FindSubmatch(out)
	if len(match) < 2 {
		return false, fmt.Errorf("could not parse HIDIdleTime")
	}

	idleNS, err := strconv.ParseUint(string(match[1]), 10, 64)
	if err != nil {
		return false, err
	}

	return time.Duration(idleNS) >= threshold, nil
}
