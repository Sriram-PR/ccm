package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/Sriram-PR/ccm/internal/usage"
	"github.com/spf13/cobra"
)

func init() {
	useCmd := &cobra.Command{
		Use:   "use <profile> [claude-args...]",
		Short: "Launch Claude Code with a profile",
		Long: `Launch Claude Code using the specified profile's credentials.
All arguments after the profile name are passed directly to claude.

Examples:
  ccm use work
  ccm use work -r
  ccm use work -p "fix the bug"
  ccm use personal -- -r    (-- is also accepted)`,
		Args:               cobra.ArbitraryArgs,
		DisableFlagParsing: true,
		RunE:               runUse,
		ValidArgsFunction:  completeProfileNames,
	}
	rootCmd.AddCommand(useCmd)
}

func runUse(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Parse profile name and claude args
	var profileName string
	var claudeArgs []string

	if len(args) == 0 {
		profileName = cfg.DefaultProfile
		if profileName == "" {
			return fmt.Errorf("no profile specified and no default set — run: ccm use <profile>")
		}
	} else {
		// Check if first arg is -- (no profile, just claude args)
		if args[0] == "--" {
			profileName = cfg.DefaultProfile
			if profileName == "" {
				return fmt.Errorf("no profile specified and no default set")
			}
			claudeArgs = args[1:]
		} else if args[0] == "--help" || args[0] == "-h" {
			return cmd.Help()
		} else {
			profileName = args[0]
			if len(args) > 1 {
				if args[1] == "--" {
					claudeArgs = args[2:]
				} else {
					// Pass remaining args directly to claude
					claudeArgs = args[1:]
				}
			}
		}
	}

	p, err := profile.Get(profileName)
	if err != nil {
		return err
	}

	if !p.IsAuthenticated() {
		fmt.Printf("%s Profile '%s' is not authenticated. Launching Claude to log in...\n\n", yellow("warn"), bold(profileName))
	} else if p.IsExpired() {
		fmt.Printf("%s Profile '%s' credentials have expired — Claude may prompt to re-authenticate\n", yellow("warn"), bold(profileName))
	}

	// Auto-switch: check usage threshold
	if cfg.Usage.AutoSwitch {
		var switched string
		var didSwitch bool
		var summary usage.WindowSummary

		if err := usage.WithLockedCache(func(cache *usage.Cache) error {
			if err := usage.UpdateProfile(cache, profileName, p.Dir); err != nil {
				fmt.Fprintf(os.Stderr, "%s Failed to update usage data: %v\n", yellow("warn"), err)
			}
			switched, didSwitch = usage.CheckThreshold(cache, profileName, cfg.Usage)
			if didSwitch {
				summary = usage.GetWindowSummary(cache, profileName, cfg.Usage.WindowHours)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "%s Auto-switch unavailable: %v\n", yellow("warn"), err)
		}

		if didSwitch {
			fmt.Printf("%s Profile '%s' exceeded threshold (%s tokens in %dh window)\n",
				yellow(">>>"), bold(profileName),
				formatTokens(summary.TotalTokens), cfg.Usage.WindowHours)
			fmt.Printf("%s Switching to '%s'\n", yellow(">>>"), bold(switched))

			sp, serr := profile.Get(switched)
			if serr != nil {
				fmt.Printf("%s Switch target '%s' not found, continuing with '%s'\n", yellow("warn"), bold(switched), bold(profileName))
			} else {
				profileName = switched
				p = sp
			}
		}
	}

	fmt.Printf("%s Using profile: %s", blue("info"), bold(profileName))
	sub := p.SubscriptionType()
	if sub != "" {
		fmt.Printf(" (%s)", dim(sub))
	}
	fmt.Println()

	// Warn if linked profile has broken symlinks
	if p.IsLinked() {
		for _, item := range profile.SharedItems {
			itemPath := filepath.Join(p.Dir, item)
			if fi, err := os.Lstat(itemPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				if _, err := os.Stat(itemPath); err != nil {
					fmt.Fprintf(os.Stderr, "%s Broken symlink: %s — run 'ccm doctor' to diagnose\n", yellow("warn"), item)
				}
			}
		}
		// Sync project sessions from shared store into profile via hard links
		if err := profile.SyncProjects(p); err != nil {
			fmt.Fprintf(os.Stderr, "%s Failed to sync projects: %v\n", yellow("warn"), err)
		}
	}

	// Find claude binary
	claudeBin, err := exec.LookPath("claude")
	if err != nil {
		return fmt.Errorf("claude not found in PATH")
	}

	// Build env with CLAUDE_CONFIG_DIR (replace if already set)
	os.Setenv("CLAUDE_CONFIG_DIR", p.Dir)
	env := os.Environ()

	// exec replaces this process with claude
	argv := append([]string{"claude"}, claudeArgs...)
	return syscall.Exec(claudeBin, argv, env)
}
