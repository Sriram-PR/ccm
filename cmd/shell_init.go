package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var shellFlag string

func init() {
	shellInitCmd := &cobra.Command{
		Use:   "shell-init",
		Short: "Print shell integration for post-session hooks",
		Long: `Print a shell function that wraps 'ccm use' to run post-session
tracking after Claude exits. Add the output to your shell profile:

  Bash/Zsh:     eval "$(ccm shell-init)"
  PowerShell:   Invoke-Expression (& ccm shell-init --shell powershell)`,
		RunE: runShellInit,
	}
	shellInitCmd.Flags().StringVar(&shellFlag, "shell", "", "Shell type: bash, zsh, powershell, pwsh (auto-detected if omitted)")
	rootCmd.AddCommand(shellInitCmd)
}

func runShellInit(cmd *cobra.Command, args []string) error {
	shell := detectShell()

	switch shell {
	case "powershell", "pwsh":
		fmt.Print(powershellInit())
	default:
		fmt.Print(bashInit())
	}
	return nil
}

func detectShell() string {
	if shellFlag != "" {
		return strings.ToLower(shellFlag)
	}
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	sh := os.Getenv("SHELL")
	return filepath.Base(sh)
}

func bashInit() string {
	return `# ccm shell integration — add to ~/.bashrc or ~/.zshrc:
#   eval "$(ccm shell-init)"

ccm() {
    local cmd="${1:-}"
    local is_use=false profile="" lockfile=""

    # Detect 'ccm use <profile>' or shorthand 'ccm <profile>'
    if [[ "$cmd" == "use" ]]; then
        is_use=true; profile="${2:-}"
    elif [[ -n "$cmd" && "$cmd" != -* && ! " profile p config status st s usage link unlink sync shell-init post-session help completion which doctor update setup install " =~ " $cmd " ]]; then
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
`
}

func powershellInit() string {
	return `# ccm shell integration — add to your PowerShell $PROFILE:
#   Invoke-Expression (& ccm shell-init --shell powershell)

function ccm {
    $cmd = if ($args.Count -gt 0) { $args[0] } else { "" }
    $isUse = $false
    $prof = ""
    $lockfile = ""

    $builtins = @("profile","p","config","status","st","s","usage","link","unlink",
                  "sync","shell-init","post-session","help","completion","which","doctor","update","setup","install")

    # Detect 'ccm use <profile>' or shorthand 'ccm <profile>'
    if ($cmd -eq "use") {
        $isUse = $true
        if ($args.Count -gt 1) { $prof = $args[1] }
    } elseif ($cmd -and $cmd -notlike "-*" -and $builtins -notcontains $cmd) {
        $isUse = $true
        $prof = $cmd
    }

    # Resolve profile and write session lock before launching claude
    if ($isUse) {
        if (-not $prof -or $prof -eq "--" -or $prof -like "-*") {
            $prof = & ccm.exe config get default_profile 2>$null
        }
        if ($prof) {
            $ccmHome = if ($env:CCM_HOME) { $env:CCM_HOME } else { Join-Path $HOME ".ccm" }
            $lockfile = Join-Path $ccmHome "profiles" $prof ".ccm-session.lock"
            $PID | Out-File -FilePath $lockfile -Encoding ascii -NoNewline -ErrorAction SilentlyContinue
        }
    }

    & ccm.exe @args
    $exitCode = $LASTEXITCODE

    if ($isUse -and $exitCode -eq 0 -and $prof) {
        & ccm.exe post-session $prof 2>$null
    }

    # Clean up session lock
    if ($lockfile) {
        Remove-Item -Path $lockfile -Force -ErrorAction SilentlyContinue
    }
    $global:LASTEXITCODE = $exitCode
}
`
}
