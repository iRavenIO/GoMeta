package plugin

import (
	"fmt"

	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewPluginCommand creates the main plugin management command
func NewPluginCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plugin",
		Short: "Manage GoMeta plugins",
		Long: `Manage GoMeta plugins including installation, removal, and configuration.

Plugins extend GoMeta's functionality with additional features like authentication,
admin panels, API helpers, and more.`,
		Example: `  # List all plugins
  gometa plugin list

  # Install a plugin from GitHub
  gometa plugin get github.com/gometa-plugins/stripe

  # Enable a plugin
  gometa plugin enable auth

  # Disable a plugin
  gometa plugin disable admin`,
	}

	// Add subcommands
	cmd.AddCommand(
		newListCommand(),
		newGetCommand(),
		newInfoCommand(),
		newEnableCommand(),
		newDisableCommand(),
		newUpdateCommand(),
		newRemoveCommand(),
		newSyncCommand(),
	)

	return cmd
}

// newListCommand creates the plugin list command
func newListCommand() *cobra.Command {
	var showAll bool
	var showEnabled bool
	var showDisabled bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all plugins",
		Long:  "List all installed plugins (both built-in and external).",
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			// Get plugins based on filters
			var plugins []plugin.Plugin
			if showEnabled {
				plugins = registry.GetEnabled()
			} else if showDisabled {
				// Get all plugins and filter disabled
				allPlugins := registry.GetAll()
				for _, p := range allPlugins {
					if !registry.IsEnabled(p.Name()) {
						plugins = append(plugins, p)
					}
				}
			} else {
				plugins = registry.GetAll()
			}

			if len(plugins) == 0 {
				fmt.Println("No plugins found")
				return nil
			}

			// Display plugins
			fmt.Println("Installed Plugins:")
			fmt.Println("==================")
			for _, p := range plugins {
				manifest := p.Manifest()
				status := "disabled"
				if registry.IsEnabled(p.Name()) {
					status = "enabled"
				}

				fmt.Printf("\n%s (v%s) [%s]\n", manifest.Name, manifest.Version, status)
				fmt.Printf("  Type: %s\n", p.Type())
				fmt.Printf("  Description: %s\n", manifest.Description)
				if manifest.Author != "" {
					fmt.Printf("  Author: %s\n", manifest.Author)
				}
				if manifest.Repository != "" {
					fmt.Printf("  Repository: %s\n", manifest.Repository)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&showAll, "all", false, "Show all plugins including disabled")
	cmd.Flags().BoolVar(&showEnabled, "enabled", false, "Show only enabled plugins")
	cmd.Flags().BoolVar(&showDisabled, "disabled", false, "Show only disabled plugins")

	return cmd
}

// newGetCommand creates the plugin get command
func newGetCommand() *cobra.Command {
	var version string
	var enable bool
	var force bool

	cmd := &cobra.Command{
		Use:   "get <repository-url>",
		Short: "Install a plugin from a repository",
		Long: `Install a plugin from a repository URL.

Supported sources:
  - GitHub: github.com/user/repo or user/repo
  - Git: https://example.com/repo.git
  - Local: file:///path/to/plugin`,
		Example: `  # Install from GitHub
  gometa plugin get github.com/gometa-plugins/stripe

  # Install specific version
  gometa plugin get github.com/gometa-plugins/stripe@v2.0.0

  # Install from local path
  gometa plugin get file:///home/user/my-plugin

  # Install and enable immediately
  gometa plugin get github.com/gometa-plugins/stripe --enable`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			loader := plugin.NewLoader(registry, projectPath, logger)

			// Parse version from URL if present
			pluginURL := args[0]
			if version == "" {
				// Check if version is in URL (e.g., repo@v1.0.0)
				if idx := lastIndex(pluginURL, "@"); idx != -1 {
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
				return fmt.Errorf("failed to get plugin: %w", err)
			}

			fmt.Println("Plugin installed successfully!")
			if !enable {
				fmt.Println("Run 'gometa plugin enable <name>' to activate the plugin.")
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&version, "version", "", "Specific version to install")
	cmd.Flags().BoolVar(&enable, "enable", false, "Enable plugin after installation")
	cmd.Flags().BoolVar(&force, "force", false, "Force reinstall even if already installed")

	// Create alias for 'get'
	cmd.Aliases = []string{"install", "add"}

	return cmd
}

// newInfoCommand creates the plugin info command
func newInfoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info <plugin-name>",
		Short: "Show detailed information about a plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			pluginName := args[0]
			p, ok := registry.Get(pluginName)
			if !ok {
				return fmt.Errorf("plugin '%s' not found", pluginName)
			}

			manifest := p.Manifest()
			config, _ := registry.GetConfig(pluginName)

			// Display detailed information
			fmt.Printf("Plugin: %s\n", manifest.Name)
			fmt.Printf("Version: %s\n", manifest.Version)
			fmt.Printf("Type: %s\n", p.Type())
			fmt.Printf("Status: %s\n", p.Status())
			fmt.Printf("Enabled: %v\n", config.Enabled)
			fmt.Printf("\nDescription: %s\n", manifest.Description)

			if manifest.Author != "" {
				fmt.Printf("Author: %s\n", manifest.Author)
			}
			if manifest.Repository != "" {
				fmt.Printf("Repository: %s\n", manifest.Repository)
			}
			if manifest.License != "" {
				fmt.Printf("License: %s\n", manifest.License)
			}

			// Compatibility
			if manifest.Compatibility.GoMeta != "" || manifest.Compatibility.Go != "" {
				fmt.Println("\nCompatibility:")
				if manifest.Compatibility.GoMeta != "" {
					fmt.Printf("  GoMeta: %s\n", manifest.Compatibility.GoMeta)
				}
				if manifest.Compatibility.Go != "" {
					fmt.Printf("  Go: %s\n", manifest.Compatibility.Go)
				}
			}

			// What it provides
			fmt.Println("\nProvides:")
			if len(manifest.Provides.Packages) > 0 {
				fmt.Printf("  Packages: %d\n", len(manifest.Provides.Packages))
				for _, pkg := range manifest.Provides.Packages {
					fmt.Printf("    - %s\n", pkg.Name)
				}
			}
			if len(manifest.Provides.Commands) > 0 {
				fmt.Printf("  Commands: %d\n", len(manifest.Provides.Commands))
				for _, cmd := range manifest.Provides.Commands {
					fmt.Printf("    - %s: %s\n", cmd.Name, cmd.Description)
				}
			}
			if len(manifest.Provides.Routes) > 0 {
				fmt.Printf("  Routes: %d\n", len(manifest.Provides.Routes))
				for _, route := range manifest.Provides.Routes {
					fmt.Printf("    - %s\n", route.Prefix)
				}
			}
			if len(manifest.Provides.Templates) > 0 {
				fmt.Printf("  Templates: %d\n", len(manifest.Provides.Templates))
			}
			if len(manifest.Provides.Migrations) > 0 {
				fmt.Printf("  Migrations: %d\n", len(manifest.Provides.Migrations))
			}

			// Dependencies
			if len(manifest.Dependencies) > 0 {
				fmt.Println("\nDependencies:")
				for _, dep := range manifest.Dependencies {
					fmt.Printf("  - %s@%s\n", dep.Package, dep.Version)
				}
			}

			// Configuration
			if len(config.Config) > 0 {
				fmt.Println("\nConfiguration:")
				for key, value := range config.Config {
					fmt.Printf("  %s: %v\n", key, value)
				}
			}

			return nil
		},
	}

	return cmd
}

// newEnableCommand creates the plugin enable command
func newEnableCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "enable <plugin-name>",
		Short: "Enable a plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			pluginName := args[0]
			if err := registry.Enable(pluginName); err != nil {
				return fmt.Errorf("failed to enable plugin: %w", err)
			}

			fmt.Printf("Plugin '%s' enabled successfully!\n", pluginName)
			return nil
		},
	}

	return cmd
}

// newDisableCommand creates the plugin disable command
func newDisableCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "disable <plugin-name>",
		Short: "Disable a plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			pluginName := args[0]
			if err := registry.Disable(pluginName); err != nil {
				return fmt.Errorf("failed to disable plugin: %w", err)
			}

			fmt.Printf("Plugin '%s' disabled successfully!\n", pluginName)
			return nil
		},
	}

	return cmd
}

// newUpdateCommand creates the plugin update command
func newUpdateCommand() *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "update [plugin-name]",
		Short: "Update plugin(s) to the latest version",
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			loader := plugin.NewLoader(registry, projectPath, logger)

			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			if all {
				// Update all external plugins
				plugins := registry.GetAll()
				for _, p := range plugins {
					if p.Type() == plugin.TypeExternal {
						fmt.Printf("Updating %s...\n", p.Name())
						if err := loader.Update(p.Name()); err != nil {
							fmt.Printf("  Error: %v\n", err)
						}
					}
				}
			} else {
				// Update specific plugin
				if len(args) == 0 {
					return fmt.Errorf("plugin name required (or use --all)")
				}

				pluginName := args[0]
				if err := loader.Update(pluginName); err != nil {
					return fmt.Errorf("failed to update plugin: %w", err)
				}

				fmt.Printf("Plugin '%s' updated successfully!\n", pluginName)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "Update all external plugins")

	return cmd
}

// newRemoveCommand creates the plugin remove command
func newRemoveCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "remove <plugin-name>",
		Short: "Remove an external plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			if err := registry.LoadManifest(); err != nil {
				logger.Debug("Failed to load manifest", "error", err)
			}

			pluginName := args[0]

			// Confirm removal if not forced
			if !force {
				fmt.Printf("Are you sure you want to remove plugin '%s'? (y/N): ", pluginName)
				var response string
				fmt.Scanln(&response)
				if response != "y" && response != "Y" {
					fmt.Println("Removal cancelled")
					return nil
				}
			}

			if err := registry.Remove(pluginName); err != nil {
				return fmt.Errorf("failed to remove plugin: %w", err)
			}

			fmt.Printf("Plugin '%s' removed successfully!\n", pluginName)
			return nil
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "Force removal without confirmation")

	// Create alias for 'remove'
	cmd.Aliases = []string{"uninstall", "delete"}

	return cmd
}

// newSyncCommand creates the plugin sync command
func newSyncCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync plugins from plugins.yaml manifest",
		Long: `Install all plugins listed in the plugins.yaml manifest file.

This is useful for setting up a new development environment or
ensuring all team members have the same plugins installed.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			logger := logger.New(logger.Config{Level: viper.GetString("log.level")})
			projectPath := viper.GetString("project.root")

			registry := plugin.NewRegistry(projectPath, logger)
			loader := plugin.NewLoader(registry, projectPath, logger)

			fmt.Println("Syncing plugins from manifest...")
			if err := loader.Sync(); err != nil {
				return fmt.Errorf("sync failed: %w", err)
			}

			fmt.Println("Plugin sync completed successfully!")
			return nil
		},
	}

	return cmd
}

// Helper function to find last index of a character
func lastIndex(s string, char string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if string(s[i]) == char {
			return i
		}
	}
	return -1
}
