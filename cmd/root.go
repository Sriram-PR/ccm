package cmd

import (
	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "ccm",
	Short:   "Claude Code Manager — manage multiple accounts and share conversations",
	Version: config.Version,
}

func Execute() error {
	rootCmd.CompletionOptions.HiddenDefaultCmd = true
	return rootCmd.Execute()
}
