package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "deepflow",
	Short: "DeepFlow - macOS Productivity Tool",
	Long:  `DeepFlow helps you stay focused by blocking distracting sites and tracking your activity.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
