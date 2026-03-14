package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show productivity stats",
	Run: func(cmd *cobra.Command, args []string) {
		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Loading stats..."
		s.Start()

		resp, err := http.Get("http://localhost:9876/api/stats")
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			color.Yellow("  Make sure daemon is running: sudo ./bin/deepflowd")
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			color.Red("✗ Error: Daemon returned %s", resp.Status)
			return
		}

		var result struct {
			Date     string         `json:"date"`
			Summary  map[string]int `json:"summary"`
			AppUsage map[string]int `json:"app_usage"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			color.Red("✗ Error decoding response: %v", err)
			return
		}

		color.Cyan("\n📊 Stats for %s\n", result.Date)

		total := result.Summary["total"]
		if total == 0 {
			color.Yellow("No activity recorded yet.")
			color.Cyan("Tip: Activity tracking runs automatically when daemon is active")
			return
		}

		fmt.Printf("\n")
		color.White("Total Time: %s", formatDuration(total))

		prodPct := float64(result.Summary["productive"]) / float64(total) * 100
		color.Green("✓ Productive: %s (%.1f%%)", formatDuration(result.Summary["productive"]), prodPct)

		disPct := float64(result.Summary["distracted"]) / float64(total) * 100
		color.Red("✗ Distracted: %s (%.1f%%)", formatDuration(result.Summary["distracted"]), disPct)

		neuPct := float64(result.Summary["neutral"]) / float64(total) * 100
		color.Yellow("○ Neutral:    %s (%.1f%%)", formatDuration(result.Summary["neutral"]), neuPct)

		fmt.Println("\n📱 Top Apps:")
		fmt.Printf("%-30s %s\n", "Application", "Duration")
		fmt.Println(strings.Repeat("-", 50))

		for app, duration := range result.AppUsage {
			if duration > 60 { // Only show apps used for > 1 min
				fmt.Printf("%-30s %s\n", app, formatDuration(duration))
			}
		}
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}

func formatDuration(seconds int) string {
	d := time.Duration(seconds) * time.Second
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	return fmt.Sprintf("%dh %dm", h, m)
}
