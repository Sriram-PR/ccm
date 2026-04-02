package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	statusCmd := &cobra.Command{
		Use:     "status",
		Aliases: []string{"st", "s"},
		Short:   "Show current configuration",
		RunE:    runStatus,
	}
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	fmt.Printf("%s v%s\n", bold("ccm"), config.Version)
	fmt.Printf("  Home: %s\n", dim(config.CCMHome()))
	fmt.Println()

	profiles, err := profile.List()
	if err != nil {
		return err
	}

	if len(profiles) == 0 {
		fmt.Printf("No profiles yet. Run: %s\n", bold("ccm profile add <name>"))
		return nil
	}

	fmt.Println(bold("Profiles"))
	for _, p := range profiles {
		auth := red("not authenticated")
		if p.IsAuthenticated() {
			sub := p.SubscriptionType()
			if sub != "" {
				auth = green(sub)
			} else {
				auth = green("authenticated")
			}
		}

		link := dim("isolated")
		if p.IsLinked() {
			link = blue("linked")
		}

		defaultMarker := ""
		if p.Name == cfg.DefaultProfile {
			defaultMarker = yellow(" (default)")
		}

		fmt.Printf("  %s %s%s  —  %s  %s\n", green("●"), bold(p.Name), defaultMarker, auth, link)
	}

	fmt.Println()

	// Sync status
	sharedDir := config.SharedDir()
	if _, err := profile.CountSharedProjects(sharedDir); err == nil {
		count, _ := profile.CountSharedProjects(sharedDir)
		fmt.Printf("%s  %d shared project(s)\n", bold("Shared"), count)
	} else {
		fmt.Printf("%s  %s\n", bold("Shared"), dim("not initialized — run 'ccm link'"))
	}

	// Usage config
	if cfg.Usage.AutoSwitch {
		fmt.Printf("%s  window=%dh, threshold=%dM tokens, order=%v\n",
			bold("Auto-switch"), cfg.Usage.WindowHours,
			cfg.Usage.WindowTokenThreshold/1_000_000,
			cfg.Usage.RotationOrder)
	}

	return nil
}
