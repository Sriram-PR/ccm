package cmd

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "ccm",
	Short:   "Claude Code Manager — manage multiple accounts and share conversations",
	Version: config.Version,
}

func Execute() error {
	if err := config.CheckHome(); err != nil {
		return err
	}
	rootCmd.CompletionOptions.HiddenDefaultCmd = true

	// Double-click detection: if launched from Explorer with no args,
	// run install + setup automatically instead of printing help.
	if len(os.Args) == 1 && isDoubleClicked() {
		return runDoubleClick()
	}

	// Shorthand: `ccm work -r` → `ccm use work -r`
	// If the first arg isn't a known command or flag, treat it as a profile name.
	// NOTE: This mutates os.Args before Cobra parses them. isKnownCommand must
	// account for all registered commands, aliases, and Cobra internal commands
	// to avoid misrouting profile names as subcommands.
	if len(os.Args) > 1 {
		first := os.Args[1]
		if !strings.HasPrefix(first, "-") && !isKnownCommand(first) {
			os.Args = append([]string{os.Args[0], "use"}, os.Args[1:]...)
		}
	}

	return rootCmd.Execute()
}

func runDoubleClick() error {
	fmt.Println()
	fmt.Printf("  %s\n", bold("ccm — Claude Code Manager"))
	fmt.Println()

	// Step 1: Install to PATH
	fmt.Printf("%s Installing ccm...\n", blue("::"))
	if err := runInstall(nil, nil); err != nil {
		fmt.Printf("\n%s Install failed: %v\n", red("✗"), err)
		waitForEnter()
		return err
	}

	// Step 2: Run setup wizard
	fmt.Println()
	fmt.Printf("%s Starting setup...\n", blue("::"))
	fmt.Println()
	if err := runSetup(nil, nil); err != nil {
		fmt.Printf("\n%s Setup failed: %v\n", red("✗"), err)
		waitForEnter()
		return err
	}

	waitForEnter()
	return nil
}

func waitForEnter() {
	fmt.Println()
	fmt.Print("Press Enter to close...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func isKnownCommand(name string) bool {
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == name || slices.Contains(cmd.Aliases, name) {
			return true
		}
	}
	// Cobra built-in commands and internal completion handlers.
	// The __ prefix covers current and potential future Cobra internals.
	return name == "help" || name == "completion" || strings.HasPrefix(name, "__")
}
