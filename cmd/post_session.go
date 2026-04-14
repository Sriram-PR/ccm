package cmd

import (
	"fmt"
	"os"
	"path/filepath"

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
	if err := writeFileAtomic(config.LastProfilePath(), []byte(profileName), 0600); err != nil {
		fmt.Fprintf(os.Stderr, "warn: could not record last-used profile: %v\n", err)
	}

	// Sync new session files back to shared store
	if p.IsLinked() {
		if err := profile.SyncProjects(p); err != nil {
			fmt.Fprintf(os.Stderr, "warn: could not sync projects: %v\n", err)
		}
	}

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

// writeFileAtomic writes data to a file via a temp file + rename to prevent
// partial writes on crash.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}
