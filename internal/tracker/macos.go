//go:build darwin

package tracker

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func GetActiveWindow() (*ActiveWindow, error) {
	script := `
    set fieldSep to "|||"
    set appName to ""
    set bundleID to ""
    set windowTitle to ""
    set tabURL to ""
    set urlSource to "none"
    set urlReason to ""

    try
        tell application "System Events"
            set frontApp to first application process whose frontmost is true
            set appName to name of frontApp
            try
                set bundleID to bundle identifier of frontApp
            on error
                set bundleID to ""
            end try
        end tell
    on error errMsg number errNum
        set urlReason to "frontapp:" & errNum & ":" & errMsg
    end try

    if appName is not "" then
        try
            tell application appName
                if (count of windows) > 0 then
                    set windowTitle to name of front window
                end if
            end tell
        on error
            -- Some apps don't support window title access
            set windowTitle to ""
        end try
    end if

    if appName is not "" then
        try
            if appName is "Brave Browser" then
                tell application "Brave Browser"
                    if (count of windows) > 0 then
                        set tabURL to URL of active tab of front window
                        if tabURL is not "" then set urlSource to "browser"
                    end if
                end tell
            else if appName is "Google Chrome" then
                tell application "Google Chrome"
                    if (count of windows) > 0 then
                        set tabURL to URL of active tab of front window
                        if tabURL is not "" then set urlSource to "browser"
                    end if
                end tell
            else if appName is "Safari" then
                tell application "Safari"
                    if (count of windows) > 0 then
                        set tabURL to URL of current tab of front window
                        if tabURL is not "" then set urlSource to "browser"
                    end if
                end tell
            else if appName is "Arc" then
                tell application "Arc"
                    if (count of windows) > 0 then
                        set tabURL to URL of active tab of front window
                        if tabURL is not "" then set urlSource to "browser"
                    end if
                end tell
            end if
        on error errMsg number errNum
            set urlReason to "browser:" & errNum & ":" & errMsg
            set tabURL to ""
        end try
    end if

    if appName is not "" and tabURL is "" then
        try
            tell application "System Events"
                tell process appName
                    if (count of windows) > 0 then
                        set tabURL to value of attribute "AXDocument" of front window
                        if tabURL is not "" then set urlSource to "axdocument"
                    end if
                end tell
            end tell
        on error errMsg number errNum
            if urlReason is "" then
                set urlReason to "ax:" & errNum & ":" & errMsg
            end if
            set tabURL to ""
        end try
    end if

    if urlReason is "" and tabURL is "" then
        set urlReason to "empty_or_unsupported"
    end if
    
    return appName & fieldSep & bundleID & fieldSep & windowTitle & fieldSep & tabURL & fieldSep & urlSource & fieldSep & urlReason
    `

	cmd := buildOsaScriptCommand(script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("osascript failed: %w (%s)", err, strings.TrimSpace(string(output)))
	}

	parts := strings.SplitN(strings.TrimSpace(string(output)), "|||", 6)
	if len(parts) < 3 {
		return nil, fmt.Errorf("unexpected output format")
	}
	tabURL := ""
	urlSource := "none"
	urlReason := ""
	if len(parts) >= 4 {
		tabURL = strings.TrimSpace(parts[3])
	}
	if len(parts) >= 5 {
		urlSource = strings.TrimSpace(parts[4])
	}
	if len(parts) >= 6 {
		urlReason = strings.TrimSpace(parts[5])
	}

	return &ActiveWindow{
		AppName:          strings.TrimSpace(parts[0]),
		BundleID:         strings.TrimSpace(parts[1]),
		WindowTitle:      strings.TrimSpace(parts[2]),
		URL:              tabURL,
		URLCaptureStatus: urlSource,
		URLCaptureReason: urlReason,
	}, nil
}

func buildOsaScriptCommand(script string) *exec.Cmd {
	if os.Geteuid() != 0 {
		return exec.Command("osascript", "-e", script)
	}

	uid, err := consoleUID()
	if err != nil || uid == 0 {
		return exec.Command("osascript", "-e", script)
	}

	return exec.Command("launchctl", "asuser", strconv.FormatUint(uint64(uid), 10), "osascript", "-e", script)
}

func consoleUID() (uint32, error) {
	info, err := os.Stat("/dev/console")
	if err != nil {
		return 0, err
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("could not resolve console uid")
	}

	return stat.Uid, nil
}
