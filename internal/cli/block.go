package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/user/deepflow/internal/database"
)

var blockCmd = &cobra.Command{
	Use:   "block",
	Short: "Manage blocked sites",
}

var blockListCmd = &cobra.Command{
	Use:   "list",
	Short: "List blocked sites",
	Run: func(cmd *cobra.Command, args []string) {
		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Fetching blocked sites..."
		s.Start()

		sites, err := fetchBlockedSites()
		s.Stop()

		if err != nil {
			color.Red("✗ Error: %v", err)
			return
		}

		if len(sites) == 0 {
			color.Yellow("No blocked sites yet. Add one with: deepflow block add <domain>")
			return
		}

		color.Cyan("\n🚫 Blocked Sites\n")
		fmt.Printf("%-10s %-30s %-8s %-15s\n", "ID", "Domain", "Active", "Bypass Until")
		fmt.Println(strings.Repeat("-", 70))

		for _, site := range sites {
			id := site.ID
			if len(id) > 8 {
				id = id[:8]
			}
			bypass := "-"
			if site.BypassUntil != nil {
				bypass = site.BypassUntil.Format("15:04")
			}
			activeStr := "✓"
			if !site.IsActive {
				activeStr = "✗"
			}
			fmt.Printf("%-10s %-30s %-8s %-15s\n", id, site.Domain, activeStr, bypass)
		}
		fmt.Println()
	},
}

var blockAddCmd = &cobra.Command{
	Use:   "add [domain]",
	Short: "Add a blocked site",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		domain := args[0]

		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = fmt.Sprintf(" Blocking %s...", domain)
		s.Start()

		reqBody, _ := json.Marshal(map[string]string{
			"domain": domain,
		})

		resp, err := http.Post("http://localhost:9876/api/blocker", "application/json", bytes.NewBuffer(reqBody))
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			color.Yellow("  Make sure daemon is running: sudo ./bin/deepflowd")
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			body, _ := io.ReadAll(resp.Body)
			color.Red("✗ Error: %s - %s", resp.Status, string(body))
			return
		}

		color.Green("✓ Blocked %s successfully", domain)
	},
}

var blockRemoveCmd = &cobra.Command{
	Use:   "remove [domain_or_id]",
	Short: "Remove a blocked site by Domain or ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		input := args[0]

		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Removing block..."
		s.Start()

		id, err := resolveID(input)
		if err != nil {
			s.Stop()
			color.Red("✗ Error: %v", err)
			return
		}

		req, _ := http.NewRequest("DELETE", "http://localhost:9876/api/blocker/"+id, nil)

		client := &http.Client{}
		resp, err := client.Do(req)
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			color.Red("✗ Error: %s - %s", resp.Status, string(body))
			return
		}

		color.Green("✓ Removed site successfully")
	},
}

var blockBypassCmd = &cobra.Command{
	Use:   "bypass [domain_or_id]",
	Short: "Temporarily unblock a site (default 10 mins)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		input := args[0]
		duration, _ := cmd.Flags().GetInt("duration")

		s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
		s.Suffix = " Activating bypass..."
		s.Start()

		id, err := resolveID(input)
		if err != nil {
			s.Stop()
			color.Red("✗ Error: %v", err)
			return
		}

		reqBody, _ := json.Marshal(map[string]int{
			"duration_minutes": duration,
		})

		resp, err := http.Post("http://localhost:9876/api/blocker/"+id+"/bypass", "application/json", bytes.NewBuffer(reqBody))
		s.Stop()

		if err != nil {
			color.Red("✗ Error connecting to daemon: %v", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			color.Red("✗ Error: %s - %s", resp.Status, string(body))
			return
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		color.Yellow("⏰ Bypass active until %v", result["bypass_until"])
		color.Cyan("   Site will be blocked again automatically")
	},
}

func init() {
	rootCmd.AddCommand(blockCmd)
	blockCmd.AddCommand(blockListCmd)
	blockCmd.AddCommand(blockAddCmd)
	blockCmd.AddCommand(blockRemoveCmd)
	blockCmd.AddCommand(blockBypassCmd)

	blockBypassCmd.Flags().IntP("duration", "d", 10, "Bypass duration in minutes")
}

// Helpers

func fetchBlockedSites() ([]database.BlockedSite, error) {
	resp, err := http.Get("http://localhost:9876/api/blocker")
	if err != nil {
		return nil, fmt.Errorf("connecting to daemon: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("daemon returned %s", resp.Status)
	}

	var sites []database.BlockedSite
	if err := json.NewDecoder(resp.Body).Decode(&sites); err != nil {
		return nil, fmt.Errorf("decoding response: %v", err)
	}
	return sites, nil
}

func resolveID(input string) (string, error) {
	sites, err := fetchBlockedSites()
	if err != nil {
		return "", err
	}

	// Try exact ID match
	for _, site := range sites {
		if site.ID == input {
			return site.ID, nil
		}
	}

	// Try Domain match
	for _, site := range sites {
		if site.Domain == input || site.Domain == "www."+input || "www."+site.Domain == input {
			return site.ID, nil
		}
	}

	// Try partial ID match (first 8 chars)
	for _, site := range sites {
		if strings.HasPrefix(site.ID, input) {
			return site.ID, nil
		}
	}

	return "", fmt.Errorf("site not found: %s", input)
}
