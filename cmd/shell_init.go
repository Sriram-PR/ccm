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
    local cmd="${1:-}"
    local is_use=false profile="" lockfile=""

    # Detect 'ccm use <profile>' or shorthand 'ccm <profile>'
    if [[ "$cmd" == "use" ]]; then
        is_use=true; profile="${2:-}"
    elif [[ -n "$cmd" && "$cmd" != -* && ! " profile p config status st s usage link unlink sync shell-init post-session help completion which doctor update refresh " =~ " $cmd " ]]; then
        is_use=true; profile="$cmd"
    fi

    # Resolve profile and write session lock before launching claude
    if [[ "$is_use" == true ]]; then
        if [[ -z "$profile" || "$profile" == "--" || "$profile" == -* ]]; then
            profile="$(command ccm config get default_profile 2>/dev/null)"
        fi
        if [[ -n "$profile" ]]; then
            lockfile="${CCM_HOME:-$HOME/.ccm}/profiles/$profile/.ccm-session.lock"
            echo "$$" > "$lockfile" 2>/dev/null
        fi
    fi

    command ccm "$@"
    local exit_code=$?

    if [[ "$is_use" == true && $exit_code -eq 0 && -n "$profile" ]]; then
        command ccm post-session "$profile" 2>/dev/null
    fi

    # Clean up session lock
    [[ -n "$lockfile" ]] && rm -f "$lockfile" 2>/dev/null
    return $exit_code
}
`)
	return nil
}
