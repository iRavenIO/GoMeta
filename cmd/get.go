package cmd

import (
	"fmt"

	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewGetCommand creates the get command (shorthand for plugin get)
func NewGetCommand() *cobra.Command {
	var version string
	var enable bool
	var force bool

	cmd := &cobra.Command{
		Use:   "get <repository-url>",
		Short: "Install a plugin from a repository (shorthand for 'plugin get')",
		Long: `Install a GoMeta plugin from a repository URL.

This is a shorthand for 'gometa plugin get' command.

Supported sources:
  - GitHub: github.com/user/repo or user/repo
  - Git: https://example.com/repo.git
  - Local: file:///path/to/plugin`,
		Example: `  # Install from GitHub
  gometa get github.com/gometa-plugins/stripe

  # Install specific version
  gometa get github.com/gometa-plugins/stripe@v2.0.0

  # Install from GitHub shorthand
  gometa get gometa-plugins/stripe

  # Install from local path
  gometa get file:///home/user/my-plugin

  # Install and enable immediately
  gometa get github.com/gometa-plugins/stripe --enable`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{
				Level:  viper.GetString("log.level"),
				Format: viper.GetString("log.format"),
			})
			projectPath := viper.GetString("project.root")
			if projectPath == "" {
				projectPath = "."
			}

			fmt.Println("Installing plugin...")

			registry := plugin.NewRegistry(projectPath, logger)
			loader := plugin.NewLoader(registry, projectPath, logger)

			// Load existing manifest
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("No existing manifest found, will create new one", "error", err)
			}

			// Parse version from URL if present
			pluginURL := args[0]
			if version == "" {
				// Check if version is in URL (e.g., repo@v1.0.0)
				if idx := lastIndexByte(pluginURL, '@'); idx != -1 {
					version = pluginURL[idx+1:]
					pluginURL = pluginURL[:idx]
				}
			}

			options := plugin.GetOptions{
				Version: version,
				Enable:  enable,
				Force:   force,
			}

			if err := loader.Get(pluginURL, options); err != nil {
				return fmt.Errorf("failed to install plugin: %w", err)
			}

			fmt.Println("\n✅ Plugin installed successfully!")

			if !enable {
				fmt.Println("\nTo activate the plugin, run:")
				fmt.Println("  gometa plugin enable <plugin-name>")
			}

			fmt.Println("\nTo see all installed plugins, run:")
			fmt.Println("  gometa plugin list")

			return nil
		},
	}

	cmd.Flags().StringVar(&version, "version", "", "Specific version to install (default: latest)")
	cmd.Flags().BoolVar(&enable, "enable", false, "Enable plugin after installation")
	cmd.Flags().BoolVar(&force, "force", false, "Force reinstall even if already installed")

	return cmd
}

// Helper function to find last index of a byte
func lastIndexByte(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}
