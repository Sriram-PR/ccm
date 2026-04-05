package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
	"github.com/spf13/cobra"
)

func init() {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "View or modify ccm configuration",
	}

	configCmd.AddCommand(configShowCmd())
	configCmd.AddCommand(configSetCmd())
	configCmd.AddCommand(configGetCmd())
	configCmd.AddCommand(configResetCmd())

	rootCmd.AddCommand(configCmd)
}

func configShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Print current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			return toml.NewEncoder(cmd.OutOrStdout()).Encode(cfg)
		},
	}
}

func configSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a config value",
		Long: `Set a configuration value. Available keys:
  default_profile              Default profile name
  usage.auto_switch            Enable auto-switch (true/false)
  usage.window_hours           Sliding window size in hours
  usage.window_token_threshold Token threshold for auto-switch
  usage.rotation_order         Comma-separated profile rotation order
  sync.repo                    Remote git repo URL
  sync.auto_sync               Auto-sync after sessions (true/false)`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			switch key {
			case "default_profile":
				if err := profile.ValidateName(value); err != nil {
					return fmt.Errorf("invalid profile name: %w", err)
				}
				if _, err := profile.Get(value); err != nil {
					return fmt.Errorf("profile '%s' does not exist", value)
				}
				cfg.DefaultProfile = value
			case "usage.auto_switch":
				b, err := strconv.ParseBool(value)
				if err != nil {
					return fmt.Errorf("expected true/false, got '%s'", value)
				}
				cfg.Usage.AutoSwitch = b
			case "usage.window_hours":
				n, err := strconv.Atoi(value)
				if err != nil || n <= 0 {
					return fmt.Errorf("expected positive integer, got '%s'", value)
				}
				cfg.Usage.WindowHours = n
			case "usage.window_token_threshold":
				n, err := strconv.ParseInt(value, 10, 64)
				if err != nil || n <= 0 {
					return fmt.Errorf("expected positive integer, got '%s'", value)
				}
				cfg.Usage.WindowTokenThreshold = n
			case "usage.rotation_order":
				names := strings.Split(value, ",")
				for i, name := range names {
					names[i] = strings.TrimSpace(name)
					if err := profile.ValidateName(names[i]); err != nil {
						return fmt.Errorf("invalid profile name '%s' in rotation_order: %w", names[i], err)
					}
					if _, err := profile.Get(names[i]); err != nil {
						return fmt.Errorf("profile '%s' in rotation_order does not exist", names[i])
					}
				}
				cfg.Usage.RotationOrder = names
			case "sync.repo":
				cfg.Sync.Repo = value
			case "sync.auto_sync":
				b, err := strconv.ParseBool(value)
				if err != nil {
					return fmt.Errorf("expected true/false, got '%s'", value)
				}
				cfg.Sync.AutoSync = b
			default:
				return fmt.Errorf("unknown key '%s' — run 'ccm config set --help' for available keys", key)
			}

			if err := config.Save(cfg); err != nil {
				return err
			}
			fmt.Printf("%s %s = %s\n", green("done"), bold(key), value)
			return nil
		},
	}
}

func configGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <key>",
		Short: "Get a config value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			var val string
			switch key {
			case "default_profile":
				val = cfg.DefaultProfile
			case "usage.auto_switch":
				val = strconv.FormatBool(cfg.Usage.AutoSwitch)
			case "usage.window_hours":
				val = strconv.Itoa(cfg.Usage.WindowHours)
			case "usage.window_token_threshold":
				val = strconv.FormatInt(cfg.Usage.WindowTokenThreshold, 10)
			case "usage.rotation_order":
				val = strings.Join(cfg.Usage.RotationOrder, ",")
			case "sync.repo":
				val = cfg.Sync.Repo
			case "sync.auto_sync":
				val = strconv.FormatBool(cfg.Sync.AutoSync)
			default:
				return fmt.Errorf("unknown key '%s'", key)
			}

			fmt.Println(val)
			return nil
		},
	}
}

func configResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset",
		Short: "Reset configuration to defaults",
		Long:  "Resets config.toml to default values. This clears default_profile, rotation_order, and all other settings.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("%s This will reset all configuration to defaults.\n", yellow("warn"))
			fmt.Printf("  Config file: %s\n", dim(config.ConfigPath()))
			fmt.Print("Continue? [y/N] ")
			var ans string
			fmt.Scanln(&ans)
			if ans != "y" && ans != "Y" {
				fmt.Println("Aborted.")
				return nil
			}
			if err := config.Save(config.DefaultConfig()); err != nil {
				return fmt.Errorf("saving default config: %w", err)
			}
			fmt.Printf("%s Configuration reset to defaults\n", green("done"))
			return nil
		},
	}
}
