package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	setupCmd := &cobra.Command{
		Use:   "setup",
		Short: "Interactive first-time setup wizard",
		Long: `Walks you through setting up ccm for the first time:
  1. Checks that Claude Code is installed
  2. Creates your first profile and authenticates
  3. Optionally creates additional profiles
  4. Sets your default profile
  5. Shows shell integration instructions`,
		RunE: runSetup,
	}
	rootCmd.AddCommand(setupCmd)
}

func runSetup(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println()
	fmt.Printf("  %s\n", bold("ccm — Claude Code Manager"))
	fmt.Printf("  %s\n", dim("First-time setup wizard"))
	fmt.Println()

	// Step 1: Check prerequisites
	fmt.Printf("%s Checking prerequisites...\n", blue("::"))
	if _, err := exec.LookPath("claude"); err != nil {
		fmt.Printf("  %s Claude Code not found in PATH\n", red("✗"))
		fmt.Println()
		fmt.Println("  Install Claude Code first:")
		if runtime.GOOS == "windows" {
			fmt.Println("    npm install -g @anthropic-ai/claude-code")
		} else {
			fmt.Println("    npm install -g @anthropic-ai/claude-code")
		}
		fmt.Println()
		return fmt.Errorf("claude not found in PATH")
	}
	fmt.Printf("  %s Claude Code found\n", green("✓"))

	if err := config.EnsureDirs(); err != nil {
		return err
	}
	fmt.Printf("  %s Config directory: %s\n", green("✓"), dim(config.CCMHome()))

	// Check for existing profiles
	existing, _ := profile.List()
	if len(existing) > 0 {
		fmt.Println()
		fmt.Printf("%s You already have %d profile(s):\n", blue("::"), len(existing))
		for _, p := range existing {
			status := red("not authenticated")
			if p.IsAuthenticated() {
				sub := p.SubscriptionType()
				if sub != "" {
					status = green(sub)
				} else {
					status = green("authenticated")
				}
			}
			fmt.Printf("  %s %s  %s\n", green("●"), bold(p.Name), status)
		}
		fmt.Println()
		fmt.Print("Continue and add more profiles? [y/N] ")
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(ans)
		if ans != "y" && ans != "Y" {
			fmt.Println("Setup complete.")
			return nil
		}
	}

	// Step 2: Create first profile
	fmt.Println()
	fmt.Printf("%s Create your first profile\n", blue("::"))
	fmt.Printf("  %s\n", dim("A profile name identifies an account (e.g., work, personal, team)"))
	fmt.Println()

	profileName := promptInput(reader, "Profile name", "work")

	p, err := profile.Create(profileName)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			fmt.Printf("  %s Profile '%s' already exists, skipping creation\n", yellow("!"), bold(profileName))
			p, _ = profile.Get(profileName)
		} else {
			return err
		}
	} else {
		fmt.Printf("  %s Created profile '%s'\n", green("✓"), bold(profileName))
	}

	// Authenticate
	if !p.IsAuthenticated() {
		fmt.Println()
		fmt.Printf("%s Launching Claude Code to authenticate '%s'\n", blue("::"), bold(profileName))
		fmt.Printf("  %s\n", dim("Log in with your account, then type /exit to return here"))
		fmt.Println()

		os.Setenv("CLAUDE_CONFIG_DIR", p.Dir)
		c := exec.Command("claude")
		c.Env = os.Environ()
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "  %s Claude exited with error: %v\n", yellow("!"), err)
		}

		// Refresh profile state
		p, _ = profile.Get(profileName)
		if p.IsAuthenticated() {
			sub := p.SubscriptionType()
			msg := "authenticated"
			if sub != "" {
				msg = fmt.Sprintf("authenticated (%s)", sub)
			}
			fmt.Printf("\n  %s Profile '%s' %s\n", green("✓"), bold(profileName), msg)
		} else {
			fmt.Printf("\n  %s Profile '%s' not authenticated — run 'ccm use %s' later to log in\n", yellow("!"), bold(profileName), profileName)
		}
	} else {
		sub := p.SubscriptionType()
		msg := "already authenticated"
		if sub != "" {
			msg = fmt.Sprintf("already authenticated (%s)", sub)
		}
		fmt.Printf("  %s Profile '%s' %s\n", green("✓"), bold(profileName), msg)
	}

	// Set as default
	setDefaultIfFirst(profileName)

	// Step 3: Additional profiles
	fmt.Println()
	for {
		fmt.Print("Add another profile? [y/N] ")
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(ans)
		if ans != "y" && ans != "Y" {
			break
		}

		extraName := promptInput(reader, "Profile name", "personal")

		ep, err := profile.Create(extraName)
		if err != nil {
			if strings.Contains(err.Error(), "already exists") {
				fmt.Printf("  %s Profile '%s' already exists, skipping\n", yellow("!"), bold(extraName))
			} else {
				fmt.Printf("  %s %v\n", red("✗"), err)
			}
			continue
		}
		fmt.Printf("  %s Created profile '%s'\n", green("✓"), bold(extraName))

		fmt.Println()
		fmt.Printf("%s Launching Claude Code to authenticate '%s'\n", blue("::"), bold(extraName))
		fmt.Printf("  %s\n", dim("Log in with a different account, then type /exit to return"))
		fmt.Println()

		os.Setenv("CLAUDE_CONFIG_DIR", ep.Dir)
		c := exec.Command("claude")
		c.Env = os.Environ()
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "  %s Claude exited with error: %v\n", yellow("!"), err)
		}

		ep, _ = profile.Get(extraName)
		if ep.IsAuthenticated() {
			sub := ep.SubscriptionType()
			msg := "authenticated"
			if sub != "" {
				msg = fmt.Sprintf("authenticated (%s)", sub)
			}
			fmt.Printf("\n  %s Profile '%s' %s\n", green("✓"), bold(extraName), msg)
		} else {
			fmt.Printf("\n  %s Profile '%s' not authenticated — run 'ccm use %s' later\n", yellow("!"), bold(extraName), extraName)
		}
		fmt.Println()
	}

	// Step 4: Choose default
	profiles, _ := profile.List()
	if len(profiles) > 1 {
		cfg, _ := config.Load()
		fmt.Println()
		fmt.Printf("%s Your profiles:\n", blue("::"))
		for _, p := range profiles {
			marker := ""
			if p.Name == cfg.DefaultProfile {
				marker = yellow(" (current default)")
			}
			fmt.Printf("  - %s%s\n", bold(p.Name), marker)
		}
		fmt.Println()

		newDefault := promptInput(reader, "Default profile", cfg.DefaultProfile)
		if _, err := profile.Get(newDefault); err == nil {
			cfg.DefaultProfile = newDefault
			config.Save(cfg)
			fmt.Printf("  %s Default profile set to '%s'\n", green("✓"), bold(newDefault))

			// Set up rotation order
			var order []string
			for _, p := range profiles {
				order = append(order, p.Name)
			}
			cfg.Usage.RotationOrder = order
			config.Save(cfg)
		}
	}

	// Step 5: Summary and next steps
	fmt.Println()
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("  %s\n", bold("Setup complete!"))
	fmt.Println(strings.Repeat("─", 50))
	fmt.Println()

	profiles, _ = profile.List()
	fmt.Printf("  %s %d profile(s) configured:\n", green("✓"), len(profiles))
	for _, p := range profiles {
		status := red("not authenticated")
		if p.IsAuthenticated() {
			sub := p.SubscriptionType()
			if sub != "" {
				status = green(sub)
			} else {
				status = green("authenticated")
			}
		}
		fmt.Printf("      %s  %s\n", bold(p.Name), status)
	}

	fmt.Println()
	fmt.Printf("  %s\n", bold("Quick reference:"))
	fmt.Println()

	cfg, _ := config.Load()
	if cfg.DefaultProfile != "" {
		fmt.Printf("    ccm %s              %s\n", cfg.DefaultProfile, dim("# launch default profile"))
	}
	if len(profiles) > 1 {
		for _, p := range profiles {
			if p.Name != cfg.DefaultProfile {
				fmt.Printf("    ccm %s          %s\n", p.Name, dim("# switch account"))
				break
			}
		}
	}
	fmt.Printf("    ccm profile ls          %s\n", dim("# list all profiles"))
	fmt.Printf("    ccm profile rm <name>   %s\n", dim("# remove a profile"))
	fmt.Printf("    ccm doctor              %s\n", dim("# check for issues"))
	fmt.Printf("    ccm status              %s\n", dim("# overview"))

	// Shell integration
	fmt.Println()
	fmt.Printf("  %s\n", bold("Shell integration (optional):"))
	fmt.Println()
	if runtime.GOOS == "windows" {
		fmt.Printf("    Add to your PowerShell $PROFILE:\n")
		fmt.Printf("    %s\n", dim("Invoke-Expression (& ccm shell-init --shell powershell)"))
	} else {
		fmt.Printf("    Add to your ~/.bashrc or ~/.zshrc:\n")
		fmt.Printf("    %s\n", dim(`eval "$(ccm shell-init)"`))
	}

	if len(profiles) > 1 {
		fmt.Println()
		fmt.Printf("  %s\n", bold("Share data between profiles (optional):"))
		fmt.Println()
		fmt.Printf("    ccm link                %s\n", dim("# share sessions, plans, plugins"))
		if runtime.GOOS == "windows" {
			fmt.Printf("    %s\n", dim("(requires Developer Mode for symlinks)"))
		}
	}

	fmt.Println()
	return nil
}

func promptInput(reader *bufio.Reader, label, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("  %s [%s]: ", label, defaultVal)
	} else {
		fmt.Printf("  %s: ", label)
	}
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal
	}
	return input
}
