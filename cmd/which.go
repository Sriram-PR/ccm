package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	whichCmd := &cobra.Command{
		Use:   "which",
		Short: "Show the last-used profile",
		RunE:  runWhich,
	}
	rootCmd.AddCommand(whichCmd)
}

func runWhich(cmd *cobra.Command, args []string) error {
	name, err := lastUsedProfile()
	if err != nil {
		return err
	}
	fmt.Println(name)
	return nil
}

func lastUsedProfile() (string, error) {
	data, err := os.ReadFile(config.LastProfilePath())
	if err == nil {
		name := strings.TrimSpace(string(data))
		if name != "" {
			if _, err := profile.Get(name); err == nil {
				return name, nil
			}
		}
	}
	// Fallback to default profile
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("cannot determine profile: %w", err)
	}
	if cfg.DefaultProfile == "" {
		return "", fmt.Errorf("no profile has been used yet and no default is set")
	}
	return cfg.DefaultProfile, nil
}
