package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install ccm to system PATH",
		Long: `Copies the current ccm binary to a permanent location and adds it
to your PATH so you can run 'ccm' from anywhere.

  Windows:     %LOCALAPPDATA%\Programs\ccm\
  Linux/macOS: /usr/local/bin/`,
		RunE: runInstall,
	}
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, args []string) error {
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate current binary: %w", err)
	}
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return fmt.Errorf("resolving binary path: %w", err)
	}

	if runtime.GOOS == "windows" {
		return installWindows(execPath)
	}
	return installUnix(execPath)
}

func installWindows(execPath string) error {
	installDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "ccm")
	destPath := filepath.Join(installDir, "ccm.exe")

	// Check if already installed there
	if filepath.Clean(execPath) == filepath.Clean(destPath) {
		fmt.Printf("%s Already installed at %s\n", green("✓"), destPath)
		return ensureWindowsPATH(installDir)
	}

	// Create directory
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("creating install directory: %w", err)
	}

	// Copy binary
	data, err := os.ReadFile(execPath)
	if err != nil {
		return fmt.Errorf("reading binary: %w", err)
	}
	if err := os.WriteFile(destPath, data, 0755); err != nil {
		return fmt.Errorf("writing binary: %w", err)
	}
	fmt.Printf("%s Installed to %s\n", green("✓"), destPath)

	return ensureWindowsPATH(installDir)
}

func ensureWindowsPATH(installDir string) error {
	userPath, err := getWindowsUserPath()
	if err != nil {
		return fmt.Errorf("reading user PATH: %w", err)
	}

	// Check if already in PATH
	for _, p := range filepath.SplitList(userPath) {
		if strings.EqualFold(filepath.Clean(p), filepath.Clean(installDir)) {
			fmt.Printf("%s Already in PATH\n", green("✓"))
			fmt.Println()
			fmt.Printf("%s Run %s to get started\n", blue("::"), bold("ccm setup"))
			return nil
		}
	}

	// Add to user PATH
	newPath := userPath
	if newPath != "" {
		newPath += ";"
	}
	newPath += installDir
	if err := setWindowsUserPath(newPath); err != nil {
		return fmt.Errorf("updating PATH: %w", err)
	}

	// Update current session too
	os.Setenv("PATH", os.Getenv("PATH")+";"+installDir)

	fmt.Printf("%s Added to user PATH\n", green("✓"))
	fmt.Println()
	fmt.Printf("%s Restart your terminal, then run %s\n", yellow("!"), bold("ccm setup"))
	return nil
}

func installUnix(execPath string) error {
	destPath := "/usr/local/bin/ccm"

	if filepath.Clean(execPath) == destPath {
		fmt.Printf("%s Already installed at %s\n", green("✓"), destPath)
		return nil
	}

	data, err := os.ReadFile(execPath)
	if err != nil {
		return fmt.Errorf("reading binary: %w", err)
	}
	if err := os.WriteFile(destPath, data, 0755); err != nil {
		// Suggest sudo
		fmt.Printf("%s Cannot write to %s (try: sudo ccm install)\n", red("✗"), destPath)
		return err
	}
	fmt.Printf("%s Installed to %s\n", green("✓"), destPath)
	fmt.Println()
	fmt.Printf("%s Run %s to get started\n", blue("::"), bold("ccm setup"))
	return nil
}
