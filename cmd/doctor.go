package cmd

import (
	"fmt"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/doctor"
	"github.com/spf13/cobra"
)

func init() {
	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check for common issues and misconfigurations",
		RunE:  runDoctor,
	}
	doctorCmd.Flags().Bool("fix", false, "Auto-fix safe issues (permissions, stale temp files)")
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDirs(); err != nil {
		return err
	}

	autoFix, _ := cmd.Flags().GetBool("fix")
	issues := doctor.RunAll()

	if len(issues) == 0 {
		fmt.Printf("%s No issues found\n", green("done"))
		return nil
	}

	var errors, warnings, infos, fixed int
	for _, issue := range issues {
		if autoFix && issue.AutoFixable {
			if err := doctor.FixIssue(issue); err == nil {
				fixed++
				prefix := green("[FIXED]")
				desc := formatIssue(issue)
				fmt.Printf("  %s %s\n", prefix, desc)
				continue
			}
		}

		var prefix string
		switch issue.Severity {
		case doctor.Error:
			prefix = red("[ERROR]")
			errors++
		case doctor.Warn:
			prefix = yellow("[WARN] ")
			warnings++
		case doctor.Info:
			prefix = blue("[INFO] ")
			infos++
		}

		desc := formatIssue(issue)
		fmt.Printf("  %s %s\n", prefix, desc)
		if issue.Fix != "" {
			fmt.Printf("          %s %s\n", dim("Fix:"), issue.Fix)
		}
	}

	fmt.Println()
	parts := []string{}
	if errors > 0 {
		parts = append(parts, fmt.Sprintf("%d error(s)", errors))
	}
	if warnings > 0 {
		parts = append(parts, fmt.Sprintf("%d warning(s)", warnings))
	}
	if infos > 0 {
		parts = append(parts, fmt.Sprintf("%d info", infos))
	}
	if fixed > 0 {
		parts = append(parts, fmt.Sprintf("%d fixed", fixed))
	}

	total := errors + warnings + infos
	if total > 0 {
		fmt.Printf("  %d issue(s) found", total)
	}
	if len(parts) > 0 {
		fmt.Printf(" (%s)", joinParts(parts))
	}
	fmt.Println()

	return nil
}

func formatIssue(issue doctor.Issue) string {
	if issue.Profile != "" {
		return fmt.Sprintf("Profile '%s': %s", bold(issue.Profile), issue.Description)
	}
	return issue.Description
}

func joinParts(parts []string) string {
	return strings.Join(parts, ", ")
}
