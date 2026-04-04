package cmd

import (
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

// completeProfileNames provides tab completion for profile name arguments.
func completeProfileNames(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	profiles, err := profile.List()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var names []cobra.Completion
	for _, p := range profiles {
		names = append(names, cobra.Completion(p.Name))
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
