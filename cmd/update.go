package cmd

import (
	"fmt"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/selfupdate"
	"github.com/spf13/cobra"
)

func init() {
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Update ccm to the latest version",
		RunE:  runUpdate,
	}
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	stop := startSpinner("Checking for updates...")
	release, err := selfupdate.LatestRelease()
	stop()
	if err != nil {
		return fmt.Errorf("checking latest release: %w", err)
	}

	latest := release.Version()
	current := config.Version

	if !selfupdate.NeedsUpdate(current, latest) {
		fmt.Printf("%s Already up to date (v%s)\n", green("done"), current)
		return nil
	}

	fmt.Printf("%s Updating v%s -> v%s\n", blue("info"), current, latest)

	asset, err := selfupdate.FindAsset(release.Assets)
	if err != nil {
		return fmt.Errorf("no binary available for this platform: %w", err)
	}

	stop = startSpinner("Downloading v" + latest + "...")
	err = selfupdate.DownloadAndReplace(asset.BrowserDownloadURL)
	stop()
	if err != nil {
		return err
	}

	fmt.Printf("%s Updated to v%s\n", green("done"), latest)
	return nil
}
