package cli

import (
	"fmt"
	"os"

	"github.com/edgardopaz/github-activity/internal/activity"
	"github.com/edgardopaz/github-activity/internal/github"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "github-activity <username>",
	Short: "Checks github activity.",
	Long:  "Uses the GitHub API to check the activity of the given user in the terminal.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]

		events, err := github.GetUserEvents(username)
		if err != nil {
			return err
		}

		fmt.Print(activity.FormatAll(events))
		return nil
	},
}

// Execute runs the root command and exits with a non-zero status on error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
