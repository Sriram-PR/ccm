package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	refreshCmd := &cobra.Command{
		Use:   "refresh",
		Short: "Sync sessions between default Claude config and linked profiles",
		Long: `Bidirectional sync: copies new session files from ~/.claude/projects/ into
the shared store and linked profiles, and copies sessions created through
ccm back into ~/.claude/projects/.

Run this so that 'claude -r' and 'ccm use <profile> -r' both see all sessions.`,
		RunE: runRefresh,
	}
	rootCmd.AddCommand(refreshCmd)
}

func runRefresh(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	// Default Claude config dir
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	defaultProjects := filepath.Join(home, ".claude", "projects")
	if _, err := os.Stat(defaultProjects); os.IsNotExist(err) {
		return fmt.Errorf("no default Claude projects found at %s", defaultProjects)
	}

	// Sync default → shared → all linked profiles
	stop := startSpinner("Syncing sessions...")
	synced, err := profile.RefreshFromDefault(defaultProjects)
	stop()
	if err != nil {
		return err
	}

	fmt.Printf("%s Synced sessions from ~/.claude/projects/ (%d project(s))\n", green("done"), synced)
	return nil
}
