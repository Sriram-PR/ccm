package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	shellInitCmd := &cobra.Command{
		Use:   "shell-init",
		Short: "Print shell integration for post-session hooks",
		Long: `Print a shell function that wraps 'ccm use' to run post-session
tracking after Claude exits. Add the output to your ~/.bashrc or ~/.zshrc:

  eval "$(ccm shell-init)"`,
		RunE: runShellInit,
	}
	rootCmd.AddCommand(shellInitCmd)
}

func runShellInit(cmd *cobra.Command, args []string) error {
	fmt.Print(`# ccm shell integration — add to ~/.bashrc or ~/.zshrc:
#   eval "$(ccm shell-init)"

ccm() {
    command ccm "$@"
    local exit_code=$?
    if [[ "$1" == "use" && $exit_code -eq 0 ]]; then
        # After claude exits, update usage tracking and optionally sync
        local profile="${2:-}"
        if [[ -z "$profile" || "$profile" == "--" || "$profile" == -* ]]; then
            profile="$(command ccm config get default_profile 2>/dev/null)"
        fi
        if [[ -n "$profile" ]]; then
            command ccm post-session "$profile" 2>/dev/null
        fi
    fi
    return $exit_code
}
`)
	return nil
}
