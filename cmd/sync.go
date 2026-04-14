package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	gsync "github.com/Sriram-PR/ccm/internal/sync"
	"github.com/spf13/cobra"
)

func init() {
	syncCmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync shared plans and memory via git",
		Long: `Commit local changes, pull from remote, and push.
Only plans/ and memory/ directories are tracked (session JSONL is excluded).`,
		RunE: runSync,
	}

	syncInitCmd := &cobra.Command{
		Use:   "init [--repo <url>]",
		Short: "Initialize git in the shared directory",
		RunE:  runSyncInit,
	}
	syncInitCmd.Flags().String("repo", "", "Remote git repo URL to clone")

	syncPushCmd := &cobra.Command{
		Use:   "push",
		Short: "Commit and push to remote",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.EnsureDirs(); err != nil {
				return err
			}
			stop := startSpinner("Pushing...")
			err := gsync.Push()
			stop()
			if err != nil {
				return err
			}
			fmt.Printf("%s Pushed to remote\n", green("done"))
			return nil
		},
	}

	syncPullCmd := &cobra.Command{
		Use:   "pull",
		Short: "Pull from remote",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.EnsureDirs(); err != nil {
				return err
			}
			stop := startSpinner("Pulling...")
			err := gsync.Pull()
			stop()
			if err != nil {
				return err
			}
			fmt.Printf("%s Pulled from remote\n", green("done"))
			return nil
		},
	}

	syncCmd.AddCommand(syncInitCmd, syncPushCmd, syncPullCmd)
	rootCmd.AddCommand(syncCmd)
}

func runSync(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	if !gsync.IsInitialized() {
		return fmt.Errorf("git not initialized — run: ccm sync init")
	}

	stop := startSpinner("Syncing...")
	err := gsync.Sync()
	stop()
	if err != nil {
		return err
	}

	fmt.Printf("%s Synced\n", green("done"))
	return nil
}

func runSyncInit(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	repo, _ := cmd.Flags().GetString("repo")
	// Fall back to configured repo if --repo flag is not provided
	if repo == "" {
		cfg, err := config.Load()
		if err == nil && cfg.Sync.Repo != "" {
			repo = cfg.Sync.Repo
		}
	}

	stop := startSpinner("Initializing git sync...")
	err := gsync.Init(repo)
	stop()
	if err != nil {
		return err
	}

	if repo != "" {
		fmt.Printf("%s Cloned %s into shared directory\n", green("done"), dim(repo))
	} else {
		fmt.Printf("%s Initialized git in %s\n", green("done"), dim(config.SharedDir()))
	}
	return nil
}
