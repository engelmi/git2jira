package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/engelmi/git2jira/git2jira/internal/config"
	"github.com/engelmi/git2jira/git2jira/internal/logging"
	"github.com/engelmi/git2jira/git2jira/internal/service"
	"github.com/spf13/cobra"
)

var logLevel *string
var rootCmd = &cobra.Command{
	Use:   "syncer",
	Short: "CLI to sync issues in Github or Gitlab to Jira",
	Long:  "CLI to sync issues in Github or Gitlab to Jira",
}

var repo *string
var confFile *string
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync GitHub/GitLab repositories to Jira",
	Run: func(cmd *cobra.Command, args []string) {
		logging.Setup(*logLevel)

		conf, err := config.Load(*confFile)
		if err != nil {
			slog.Error("Failed to load configuration", "error", err.Error())
		}
		if err := service.New(conf).Sync(*repo); err != nil {
			slog.Error("Failed to synchronize", "error", err.Error())
		}
	},
}
var syncIssuesCmd = &cobra.Command{
	Use:   "issues",
	Short: "Sync only GitHub/GitLab issues to Jira",
	Run: func(cmd *cobra.Command, args []string) {
		logging.Setup(*logLevel)

		conf, err := config.Load(*confFile)
		if err != nil {
			slog.Error("Failed to load configuration", "error", err.Error())
		}
		if err := service.New(conf).SyncIssues(*repo); err != nil {
			slog.Error("Failed to synchronize issues", "error", err.Error())
		}
	},
}
var syncCommentsCmd = &cobra.Command{
	Use:   "comments",
	Short: "Sync only GitHub/GitLab issue comments to Jira",
	Run: func(cmd *cobra.Command, args []string) {
		logging.Setup(*logLevel)

		conf, err := config.Load(*confFile)
		if err != nil {
			slog.Error("Failed to load configuration", "error", err.Error())
		}
		if err := service.New(conf).SyncIssuesComments(*repo); err != nil {
			slog.Error("Failed to synchronize issue comments", "error", err.Error())
		}
	},
}

const version = "v1.0.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Prints the current version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

func init() {
	// version command
	rootCmd.AddCommand(versionCmd)

	// sync command
	logLevel = syncCmd.Flags().String("log-level", "info", "Possible log levels: debug, info, warn, error")
	repo = syncCmd.Flags().String("repo", "", "The name of the git repository to synchronize issues to jira")
	confFile = syncCmd.Flags().String("conf", ".sync.yaml", "The path to the file name containing the synchronization information")
	// sync issues command
	syncCmd.AddCommand(syncIssuesCmd)
	// sync comments command
	syncCmd.AddCommand(syncCommentsCmd)

	rootCmd.AddCommand(syncCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
