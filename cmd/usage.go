package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/Sriram-PR/ccm/internal/usage"
	"github.com/spf13/cobra"
)

func init() {
	usageCmd := &cobra.Command{
		Use:   "usage [profile]",
		Short: "Show token usage per profile",
		Long: `Display token usage within the configured sliding window.
If no profile is specified, shows usage for all profiles.`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProfileNames,
		RunE:              runUsage,
	}
	rootCmd.AddCommand(usageCmd)
}

func runUsage(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	var profiles []profile.Profile
	if len(args) == 1 {
		p, err := profile.Get(args[0])
		if err != nil {
			return err
		}
		profiles = []profile.Profile{p}
	} else {
		profiles, err = profile.List()
		if err != nil {
			return err
		}
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found.")
		return nil
	}

	// Update cache with file lock, then collect summaries for display
	windowHours := cfg.Usage.WindowHours
	if windowHours <= 0 {
		windowHours = 5
	}

	summaries := make(map[string]usage.WindowSummary)
	if err := usage.WithLockedCache(func(cache *usage.Cache) error {
		for _, p := range profiles {
			if err := usage.UpdateProfile(cache, p.Name, p.Dir); err != nil {
				fmt.Printf("%s Could not scan usage for '%s': %v\n", yellow("warn"), p.Name, err)
			}
		}
		for _, p := range profiles {
			summaries[p.Name] = usage.GetWindowSummary(cache, p.Name, windowHours)
		}
		return nil
	}); err != nil {
		fmt.Printf("%s Could not update usage cache: %v\n", yellow("warn"), err)
	}

	fmt.Printf("%s (last %d hours)\n\n", bold("Token Usage"), windowHours)

	for _, p := range profiles {
		summary := summaries[p.Name]

		thresholdIndicator := ""
		if cfg.Usage.AutoSwitch && cfg.Usage.WindowTokenThreshold > 0 {
			pct := float64(summary.TotalTokens) / float64(cfg.Usage.WindowTokenThreshold) * 100
			if pct >= 100 {
				thresholdIndicator = fmt.Sprintf("  %s", red(fmt.Sprintf("%.0f%% of threshold", pct)))
			} else if pct >= 80 {
				thresholdIndicator = fmt.Sprintf("  %s", yellow(fmt.Sprintf("%.0f%% of threshold", pct)))
			} else {
				thresholdIndicator = fmt.Sprintf("  %s", dim(fmt.Sprintf("%.0f%% of threshold", pct)))
			}
		}

		fmt.Printf("  %s %s%s\n", green("●"), bold(p.Name), thresholdIndicator)
		fmt.Printf("    Input:    %s tokens\n", formatTokens(summary.InputTokens))
		fmt.Printf("    Output:   %s tokens\n", formatTokens(summary.OutputTokens))
		fmt.Printf("    Cache R:  %s tokens\n", formatTokens(summary.CacheRead))
		fmt.Printf("    Cache W:  %s tokens\n", formatTokens(summary.CacheCreate))
		fmt.Printf("    %s  %s tokens (%d messages)\n", bold("Total:"), bold(formatTokens(summary.TotalTokens)), summary.EntryCount)
		fmt.Println()
	}

	return nil
}

func formatTokens(n int64) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}
