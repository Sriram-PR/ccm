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
    # Detect 'ccm use <profile>' or shorthand 'ccm <profile>'
    local cmd="${1:-}"
    local is_use=false
    if [[ "$cmd" == "use" ]]; then
        is_use=true
    elif [[ -n "$cmd" && "$cmd" != -* && ! " profile p config status st s usage link unlink sync shell-init post-session help completion which doctor " =~ " $cmd " ]]; then
        is_use=true
    fi
    if [[ "$is_use" == true && $exit_code -eq 0 ]]; then
        local profile
        if [[ "$cmd" == "use" ]]; then
            profile="${2:-}"
        else
            profile="$cmd"
        fi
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
