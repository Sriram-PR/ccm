package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	linkCmd := &cobra.Command{
		Use:   "link [name]",
		Short: "Share sessions, plans, plugins, and settings across profiles",
		Long: `Creates symlinks from profiles to a shared directory so they see the
same conversations, plans, plugins, and permission settings.

If a profile name is given, only that profile is linked.
Without a name, all profiles are linked.

Shared items: projects/, plans/, plugins/, settings.json
Isolated per-profile: .credentials.json, history.jsonl, sessions/, file-history/`,
		Args:              cobra.MaximumNArgs(1),
		RunE:              runLink,
		ValidArgsFunction: completeProfileNames,
	}

	unlinkCmd := &cobra.Command{
		Use:   "unlink [name]",
		Short: "Stop sharing — copy shared data back into profiles",
		Long: `Removes symlinks and copies shared data back into profiles.

If a profile name is given, only that profile is unlinked.
Without a name, all linked profiles are unlinked.`,
		Args:              cobra.MaximumNArgs(1),
		RunE:              runUnlink,
		ValidArgsFunction: completeProfileNames,
	}

	rootCmd.AddCommand(linkCmd)
	rootCmd.AddCommand(unlinkCmd)
}

func runLink(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	// Link a single profile
	if len(args) == 1 {
		name := args[0]
		stop := startSpinner("Linking " + name + "...")
		err := profile.LinkOne(name)
		stop()
		if err != nil {
			return err
		}
		fmt.Printf("%s Linked %s\n", green("done"), bold(name))
		count, _ := profile.CountSharedProjects(config.SharedDir())
		fmt.Printf("\n%s Profile now shares conversations (%d project(s))\n", green("done"), count)
		return nil
	}

	// Link all profiles
	profiles, err := profile.List()
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return fmt.Errorf("no profiles found — run: ccm profile add <name>")
	}

	stop := startSpinner("Linking profiles...")
	linked, err := profile.LinkAll()
	stop()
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

	// Unlink a single profile
	if len(args) == 1 {
		name := args[0]
		p, err := profile.Get(name)
		if err != nil {
			return err
		}
		if profile.IsActive(p) {
			return fmt.Errorf("cannot unlink — profile '%s' has an active session", name)
		}
		stop := startSpinner("Unlinking " + name + "...")
		err = profile.UnlinkOne(name)
		stop()
		if err != nil {
			return err
		}
		fmt.Printf("%s Unlinked %s (data copied back)\n", green("done"), bold(name))
		return nil
	}

	// Unlink all profiles
	profiles, err := profile.List()
	if err != nil {
		return fmt.Errorf("listing profiles: %w", err)
	}
	for _, p := range profiles {
		if p.IsLinked() && profile.IsActive(p) {
			return fmt.Errorf("cannot unlink — profile '%s' has an active session", p.Name)
		}
	}

	stop := startSpinner("Unlinking profiles...")
	unlinked, err := profile.UnlinkAll()
	stop()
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
