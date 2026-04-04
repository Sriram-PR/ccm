package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	linkCmd := &cobra.Command{
		Use:   "link",
		Short: "Share sessions, plans, plugins, and settings across all profiles",
		Long: `Creates symlinks from each profile to a shared directory so all profiles
see the same conversations, plans, plugins, and permission settings.

Shared items: projects/, plans/, plugins/, settings.json
Isolated per-profile: .credentials.json, history.jsonl, sessions/, file-history/`,
		RunE: runLink,
	}

	unlinkCmd := &cobra.Command{
		Use:   "unlink",
		Short: "Stop sharing — copy shared data back into each profile",
		RunE:  runUnlink,
	}

	rootCmd.AddCommand(linkCmd)
	rootCmd.AddCommand(unlinkCmd)
}

func runLink(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	profiles, err := profile.List()
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return fmt.Errorf("no profiles found — run: ccm profile add <name>")
	}

	linked, err := profile.LinkAll()
	if err != nil {
		return err
	}

	for _, name := range linked {
		fmt.Printf("%s Linked %s\n", green("done"), bold(name))
	}

	count, _ := profile.CountSharedProjects(config.SharedDir())
	fmt.Printf("\n%s All profiles now share conversations (%d project(s))\n", green("done"), count)
	return nil
}

func runUnlink(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	// Check for active sessions before unlinking
	profiles, err := profile.List()
	if err != nil {
		return fmt.Errorf("listing profiles: %w", err)
	}
	for _, p := range profiles {
		if p.IsLinked() && profile.IsActive(p) {
			return fmt.Errorf("cannot unlink — profile '%s' has an active session", p.Name)
		}
	}

	unlinked, err := profile.UnlinkAll()
	if err != nil {
		return err
	}

	if len(unlinked) == 0 {
		fmt.Println("No profiles are currently linked.")
		return nil
	}

	for _, name := range unlinked {
		fmt.Printf("%s Unlinked %s (data copied back)\n", green("done"), bold(name))
	}
	return nil
}
