package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var bold = color.New(color.Bold).SprintFunc()
var green = color.New(color.FgGreen).SprintFunc()
var red = color.New(color.FgRed).SprintFunc()
var blue = color.New(color.FgBlue).SprintFunc()
var dim = color.New(color.Faint).SprintFunc()
var yellow = color.New(color.FgYellow).SprintFunc()

func init() {
	profileCmd := &cobra.Command{
		Use:     "profile",
		Aliases: []string{"p"},
		Short:   "Manage Claude Code profiles",
	}

	profileCmd.AddCommand(profileAddCmd())
	profileCmd.AddCommand(profileImportCmd())
	profileCmd.AddCommand(profileLsCmd())
	profileCmd.AddCommand(profileRmCmd())
	profileCmd.AddCommand(profileRenameCmd())

	rootCmd.AddCommand(profileCmd)
}

func profileAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <name>",
		Short: "Create a profile and authenticate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := config.EnsureDirs(); err != nil {
				return err
			}

			if _, err := exec.LookPath("claude"); err != nil {
				return fmt.Errorf("claude not found in PATH — install Claude Code first")
			}

			p, err := profile.Create(name)
			if err != nil {
				return err
			}

			fmt.Printf("%s Created profile '%s'\n", green("done"), bold(name))
			fmt.Printf("  Config dir: %s\n", dim(p.Dir))
			fmt.Println()
			fmt.Println("Launching Claude Code to authenticate...")
			fmt.Printf("%s Complete the login flow, then exit with /exit or Ctrl+C\n", dim("hint"))
			fmt.Println()

			os.Setenv("CLAUDE_CONFIG_DIR", p.Dir)
			c := exec.Command("claude")
			c.Env = os.Environ()
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if err := c.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "\n%s Failed to launch claude: %v\n", yellow("warn"), err)
			}

			if p.IsAuthenticated() {
				fmt.Printf("\n%s Profile '%s' authenticated\n", green("done"), bold(name))
			} else {
				fmt.Printf("\n%s Profile '%s' created but not authenticated. Run: ccm use %s\n", yellow("warn"), bold(name), name)
			}

			setDefaultIfFirst(name)
			return nil
		},
	}
}

func profileImportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import <name> [source-dir]",
		Short: "Import existing ~/.claude as a profile",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("cannot determine home directory: %w (set $HOME)", err)
			}
			source := filepath.Join(home, ".claude")
			if len(args) > 1 {
				source = args[1]
			}

			if err := config.EnsureDirs(); err != nil {
				return err
			}

			fmt.Printf("%s Importing from %s...\n", blue("info"), dim(source))
			p, err := profile.Import(name, source)
			if err != nil {
				return err
			}

			fmt.Printf("%s Profile '%s' imported\n", green("done"), bold(name))
			fmt.Printf("  Config dir: %s\n", dim(p.Dir))

			if p.IsAuthenticated() {
				sub := p.SubscriptionType()
				if sub != "" {
					fmt.Printf("  Account:    %s\n", sub)
				}
			}

			setDefaultIfFirst(name)
			return nil
		},
	}
}

func profileLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list", "l"},
		Short:   "List all profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.EnsureDirs(); err != nil {
				return err
			}

			profiles, err := profile.List()
			if err != nil {
				return err
			}

			if len(profiles) == 0 {
				fmt.Printf("No profiles yet. Run: %s\n", bold("ccm profile add <name>"))
				return nil
			}

			cfg, err := config.Load()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s Could not load config: %v\n", yellow("warn"), err)
			}

			fmt.Println(bold("Profiles"))
			fmt.Println()
			for _, p := range profiles {
				auth := red("not authenticated")
				if p.IsAuthenticated() {
					sub := p.SubscriptionType()
					if sub != "" {
						auth = green(sub)
					} else {
						auth = green("authenticated")
					}
					if p.IsExpired() {
						auth = auth + " " + yellow("(expired)")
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

				fmt.Printf("  %s %s%s\n", green("●"), bold(p.Name), defaultMarker)
				fmt.Printf("    %s  %s\n", auth, link)
			}
			return nil
		},
	}
}

func profileRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "rm <name>",
		Aliases:           []string{"remove"},
		Short:             "Remove a profile",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeProfileNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("cannot verify default profile (config unreadable): %w", err)
			}
			if cfg.DefaultProfile == name {
				return fmt.Errorf("cannot remove the default profile '%s' — change the default first", name)
			}

			p, err := profile.Get(name)
			if err != nil {
				return err
			}

			if profile.IsActive(p) {
				return fmt.Errorf("cannot remove profile '%s' — it has an active session", name)
			}

			if !p.IsLinked() {
				fmt.Printf("%s Profile '%s' has local project data that will be deleted.\n", yellow("warn"), bold(name))
				fmt.Print("Continue? [y/N] ")
				var ans string
				fmt.Scanln(&ans)
				if ans != "y" && ans != "Y" {
					fmt.Println("Aborted.")
					return nil
				}
			}

			if err := profile.Remove(name); err != nil {
				return err
			}
			fmt.Printf("%s Profile '%s' removed\n", green("done"), bold(name))

			// Scrub deleted profile from rotation_order (locked to prevent concurrent races)
			if err := config.WithLocked(func(c *config.Config) error {
				c.Usage.RotationOrder = slices.DeleteFunc(c.Usage.RotationOrder, func(s string) bool {
					return s == name
				})
				return nil
			}); err != nil {
				fmt.Fprintf(os.Stderr, "%s Could not update config: %v\n", yellow("warn"), err)
			}

			return nil
		},
	}
}

func profileRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "rename <old-name> <new-name>",
		Short:             "Rename a profile",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeProfileNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			oldName, newName := args[0], args[1]

			p, err := profile.Get(oldName)
			if err != nil {
				return err
			}
			if profile.IsActive(p) {
				return fmt.Errorf("cannot rename profile '%s' — it has an active session", oldName)
			}

			if err := profile.Rename(oldName, newName); err != nil {
				return err
			}

			// Update config references
			cfg, err := config.Load()
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s Could not load config: %v\n", yellow("warn"), err)
			} else {
				changed := false
				if cfg.DefaultProfile == oldName {
					cfg.DefaultProfile = newName
					changed = true
				}
				for i, name := range cfg.Usage.RotationOrder {
					if name == oldName {
						cfg.Usage.RotationOrder[i] = newName
						changed = true
					}
				}
				if changed {
					if err := config.Save(cfg); err != nil {
						fmt.Fprintf(os.Stderr, "%s Could not update config: %v\n", yellow("warn"), err)
					}
				}
			}

			fmt.Printf("%s Renamed '%s' to '%s'\n", green("done"), bold(oldName), bold(newName))
			return nil
		},
	}
}

func setDefaultIfFirst(name string) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s Could not load config: %v\n", yellow("warn"), err)
		return
	}
	if cfg.DefaultProfile == "" {
		cfg.DefaultProfile = name
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "%s Could not save config: %v\n", yellow("warn"), err)
			return
		}
		fmt.Printf("%s Set '%s' as default profile\n", blue("info"), bold(name))
	}
}
