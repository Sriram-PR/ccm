package cmd

import (
	"fmt"
	"os"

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

	// Update usage cache (with file lock to prevent concurrent corruption)
	if err := usage.WithLockedCache(func(cache *usage.Cache) error {
		return usage.UpdateProfile(cache, p.Name, p.Dir)
	}); err != nil {
		return fmt.Errorf("updating usage: %w", err)
	}

	// Record last-used profile for `ccm which`
	os.WriteFile(config.LastProfilePath(), []byte(profileName), 0600)

	// Auto-sync if configured
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warn: could not load config: %v\n", err)
	}
	if cfg.Sync.AutoSync && gsync.IsInitialized() {
		if err := gsync.Sync(); err != nil {
			fmt.Fprintf(os.Stderr, "warn: auto-sync failed: %v\n", err)
		}
	}

	return nil
}
