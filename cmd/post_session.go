package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	gsync "github.com/Sriram-PR/ccm/internal/sync"
	"github.com/Sriram-PR/ccm/internal/usage"
	"github.com/spf13/cobra"
)

func init() {
	postSessionCmd := &cobra.Command{
		Use:    "post-session <profile>",
		Short:  "Update usage tracking after a session (internal)",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE:   runPostSession,
	}
	rootCmd.AddCommand(postSessionCmd)
}

func runPostSession(cmd *cobra.Command, args []string) error {
	profileName := args[0]

	if err := config.EnsureDirs(); err != nil {
		return err
	}

	p, err := profile.Get(profileName)
	if err != nil {
		return err
	}

	// Update usage cache
	cache, err := usage.LoadCache()
	if err != nil {
		return fmt.Errorf("loading cache: %w", err)
	}

	if err := usage.UpdateProfile(cache, p.Name, p.Dir); err != nil {
		return fmt.Errorf("updating usage: %w", err)
	}

	if err := usage.SaveCache(cache); err != nil {
		return fmt.Errorf("saving cache: %w", err)
	}

	// Auto-sync if configured
	cfg, _ := config.Load()
	if cfg.Sync.AutoSync && gsync.IsInitialized() {
		_ = gsync.Sync()
	}

	return nil
}
