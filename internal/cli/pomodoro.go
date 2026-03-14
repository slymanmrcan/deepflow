package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var pomodoroCmd = &cobra.Command{
	Use:   "pomodoro",
	Short: "Manage Pomodoro timer",
}

var pomodoroStartCmd = &cobra.Command{
	Use:   "start [work|short|long]",
	Short: "Start a Pomodoro session",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		state := args[0]
		if state == "short" {
			state = "short_break"
		}
		if state == "long" {
			state = "long_break"
		}

		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Starting Pomodoro..."
		s.Start()

		reqBody, _ := json.Marshal(map[string]string{
			"state": state,
		})

		resp, err := http.Post("http://localhost:9876/api/pomodoro/start", "application/json", bytes.NewBuffer(reqBody))
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			color.Yellow("  Make sure daemon is running: sudo ./bin/deepflowd")
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			color.Red("✗ Error: %s", body)
			return
		}

		emoji := "🍅"
		if state == "short_break" {
			emoji = "☕"
		} else if state == "long_break" {
			emoji = "🌴"
		}

		color.Green("%s Pomodoro started: %s", emoji, state)
		color.Cyan("   Use 'deepflow pomodoro status' to check progress")
	},
}

var pomodoroStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Get timer status",
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := http.Get("http://localhost:9876/api/pomodoro/status")
		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			return
		}
		defer resp.Body.Close()

		var status struct {
			State     string `json:"state"`
			Remaining int64  `json:"remaining"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
			color.Red("✗ Error decoding response: %v", err)
			return
		}

		if status.State == "idle" {
			color.Yellow("⏸  No active Pomodoro session")
			color.Cyan("   Start one with: deepflow pomodoro start work")
			return
		}

		color.Cyan("\n⏱  Pomodoro Status\n")
		color.White("State: %s", status.State)
		color.White("Remaining: %s", formatRemaining(status.Remaining))
		fmt.Println()
	},
}

var pomodoroStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the timer",
	Run: func(cmd *cobra.Command, args []string) {
		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Stopping Pomodoro..."
		s.Start()

		resp, err := http.Post("http://localhost:9876/api/pomodoro/stop", "application/json", nil)
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			return
		}
		defer resp.Body.Close()

		color.Green("✓ Pomodoro stopped")
	},
}

func init() {
	rootCmd.AddCommand(pomodoroCmd)
	pomodoroCmd.AddCommand(pomodoroStartCmd)
	pomodoroCmd.AddCommand(pomodoroStatusCmd)
	pomodoroCmd.AddCommand(pomodoroStopCmd)
}

func formatRemaining(remainingNs int64) string {
	d := time.Duration(remainingNs)
	if d < 0 {
		d = 0
	}
	mins := int(d / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	return fmt.Sprintf("%02d:%02d", mins, secs)
}
