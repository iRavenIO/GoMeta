package cmd

import (
	"fmt"
	"log/slog"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/internal/runtime"
	"github.com/kousha/gometa/modules/builder"
	"github.com/kousha/gometa/modules/generator"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/scaffold"
	"github.com/kousha/gometa/modules/template"
	"github.com/kousha/gometa/pkg/plugin"

	// Import built-in plugins
	adminPlugin "github.com/kousha/gometa/plugins/admin"
	authPlugin "github.com/kousha/gometa/plugins/auth"
	migrationPlugin "github.com/kousha/gometa/plugins/migration"

	"github.com/spf13/cobra"
)

var (
	generateOnly bool
	noBuild      bool
	verbose      bool
	noPlugins    bool // Option to disable plugins
)

// NewCompileCommand creates the compile command with plugin support
func NewCompileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compile",
		Short: "Generate code and build executable",
		Long: `Compile parses your models, generates code (handlers, services, repositories, etc.),
generates the main.go file with HTTP server and routing, and builds the executable.

This command now supports the plugin system. Enabled plugins will participate in the
code generation pipeline.

Example:
  gometa compile
  gometa compile --config custom.yaml
  gometa compile --no-build    # Generate code only, don't build
  gometa compile --no-plugins  # Run without plugins
  gometa compile --verbose     # Show detailed output`,
		RunE: runCompileWithPlugins,
	}

	// Flags
	cmd.Flags().BoolVar(&noBuild, "no-build", false, "Generate code only, don't build executable")
	cmd.Flags().BoolVarP(&generateOnly, "generate-only", "g", false, "Alias for --no-build")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show verbose output with colors")
	cmd.Flags().BoolVar(&noPlugins, "no-plugins", false, "Disable plugin loading")

	return cmd
}

func runCompileWithPlugins(cmd *cobra.Command, args []string) error {
	// Load configuration with validation
	config, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Configure logging based on verbose flag
	if verbose {
		stdout := "stdout"
		config.Logging.Output = &stdout
		config.Logging.Format = "text" // Use text format for colored output
	}

	// Create logger
	log := logger.New(logger.Config{
		Level:  config.Logging.Level,
		Format: config.Logging.Format,
		Output: "stdout",
	})

	// Create plugin-aware runtime
	rt := runtime.NewPluginRuntime(config)

	log.Info("Starting code generation pipeline with plugin support")

	// Register core modules first (these cannot be disabled)
	if err := registerCoreModules(rt, log); err != nil {
		return fmt.Errorf("failed to register core modules: %w", err)
	}

	// Register and load plugins unless disabled
	if !noPlugins {
		// Create built-in plugins (don't register as modules yet)
		builtInPlugins, err := registerBuiltInPlugins(rt, log)
		if err != nil {
			return fmt.Errorf("failed to create built-in plugins: %w", err)
		}

		// Register built-in plugins to registry (not as modules)
		for _, p := range builtInPlugins {
			if err := rt.RegisterPluginToRegistry(p); err != nil {
				log.Warn("Failed to register built-in plugin", "plugin", p.Name(), "error", err)
			}
		}

		// Load manifest and enable/disable from it
		if err := rt.LoadPlugins(); err != nil {
			log.Warn("Failed to load plugin manifest", "error", err)
		}

		// NOW register enabled plugins as modules
		for _, p := range rt.GetEnabledPlugins() {
			if err := rt.RegisterModule(p); err != nil {
				log.Warn("Failed to register plugin as module", "plugin", p.Name(), "error", err)
			}
		}

		// Display enabled plugins
		enabledPlugins := rt.GetEnabledPlugins()
		if len(enabledPlugins) > 0 {
			log.Info("Enabled plugins", "count", len(enabledPlugins))
			if verbose {
				for _, p := range enabledPlugins {
					manifest := p.Manifest()
					log.Debug("Plugin loaded",
						"name", manifest.Name,
						"version", manifest.Version,
						"type", p.Type())
				}
			}
		}
	}

	// Builder module (conditional)
	if !noBuild && !generateOnly {
		if err := rt.RegisterModule(builder.New()); err != nil {
			return fmt.Errorf("failed to register builder: %w", err)
		}
	}

	// Create execution context
	// We need to convert logger.Logger to *slog.Logger for core.NewContext
	var slogLogger *slog.Logger
	if adapter, ok := log.(*logger.SlogAdapter); ok {
		slogLogger = adapter.Slog()
	} else {
		// Fallback: create a default slog logger if conversion fails
		slogLogger = slog.Default()
	}
	ctx := core.NewContext(config, slogLogger)

	// Set compilation flags in context
	ctx.Set("no_build", noBuild || generateOnly)
	ctx.Set("verbose", verbose)

	// Execute the runtime with all modules and plugins
	if err := rt.Execute(ctx); err != nil {
		log.Error("Code generation pipeline failed", "error", err)
		return fmt.Errorf("compilation failed: %w", err)
	}

	// Display success message
	if noBuild || generateOnly {
		log.Info("Code generation completed successfully")
		log.Info("Run 'go build' to build the executable")
	} else {
		log.Info("Compilation completed successfully")
		log.Info("Executable built: ./bin/app")
	}

	// Show plugin commands if any plugins are enabled
	if !noPlugins && len(rt.GetEnabledPlugins()) > 0 {
		fmt.Println("\nAvailable plugin commands:")
		for _, p := range rt.GetEnabledPlugins() {
			cmds := p.GetCommands()
			if len(cmds) > 0 {
				fmt.Printf("  From %s plugin:\n", p.Name())
				for _, cmd := range cmds {
					fmt.Printf("    gometa %s - %s\n", cmd.Use, cmd.Short)
				}
			}
		}
	}

	return nil
}

// registerCoreModules registers the essential core modules
func registerCoreModules(rt *runtime.PluginRuntime, log logger.Logger) error {
	log.Debug("Registering core modules")

	// 1. Parser - parses models (ESSENTIAL)
	if err := rt.RegisterModule(parser.NewParser()); err != nil {
		return fmt.Errorf("failed to register parser: %w", err)
	}

	// 2. Template - loads templates (ESSENTIAL)
	if err := rt.RegisterModule(template.NewTemplateModule()); err != nil {
		return fmt.Errorf("failed to register template module: %w", err)
	}

	// 3. Generator - generates code from templates (ESSENTIAL)
	if err := rt.RegisterModule(generator.New()); err != nil {
		return fmt.Errorf("failed to register generator: %w", err)
	}

	// 4. Scaffold - generates project structure (ESSENTIAL)
	if err := rt.RegisterModule(scaffold.NewRouteGenerator()); err != nil {
		return fmt.Errorf("failed to register scaffold: %w", err)
	}

	return nil
}

// registerBuiltInPlugins creates and returns built-in plugins without registering them as modules
func registerBuiltInPlugins(rt *runtime.PluginRuntime, log logger.Logger) ([]plugin.Plugin, error) {
	log.Debug("Creating built-in plugins")

	var plugins []plugin.Plugin

	// Create authentication plugin
	authP := authPlugin.New(log)
	plugins = append(plugins, authP)

	// Create admin plugin
	adminP := adminPlugin.New(log)
	plugins = append(plugins, adminP)

	// Create migration plugin
	migrationP := migrationPlugin.New(log)
	plugins = append(plugins, migrationP)

	// Note: More built-in plugins can be added here as they are developed
	// Examples: API plugin, Policy plugin, etc.

	return plugins, nil
}

// Helper function to display compilation summary
func displayCompilationSummary(rt *runtime.PluginRuntime, ctx *core.Context, log logger.Logger) {
	// Count generated files
	if generatedFiles, ok := ctx.Get("generated_files"); ok {
		if files, ok := generatedFiles.([]string); ok {
			log.Info("Generation summary", "files_generated", len(files))

			if verbose {
				fmt.Println("\nGenerated files:")
				for _, file := range files {
					fmt.Printf("  ✓ %s\n", file)
				}
			}
		}
	}

	// Show model count
	if models, ok := ctx.Get("parsed_models"); ok {
		if modelList, ok := models.([]interface{}); ok {
			log.Info("Models processed", "count", len(modelList))
		}
	}

	// Show plugin contributions
	enabledPlugins := rt.GetEnabledPlugins()
	for _, p := range enabledPlugins {
		manifest := p.Manifest()

		// Count plugin contributions
		templateCount := len(p.GetTemplates())
		packageCount := len(p.GetPackages())
		commandCount := len(p.GetCommands())

		if templateCount > 0 || packageCount > 0 || commandCount > 0 {
			log.Debug("Plugin contributions",
				"plugin", manifest.Name,
				"templates", templateCount,
				"packages", packageCount,
				"commands", commandCount)
		}
	}
}

// Helper function to validate plugin compatibility
func validatePluginCompatibility(rt *runtime.PluginRuntime, log logger.Logger) error {
	for _, p := range rt.GetEnabledPlugins() {
		if err := p.Validate(); err != nil {
			manifest := p.Manifest()
			log.Error("Plugin validation failed",
				"plugin", manifest.Name,
				"error", err)

			// Disable incompatible plugin
			if err := rt.DisablePlugin(manifest.Name); err != nil {
				log.Warn("Failed to disable incompatible plugin",
					"plugin", manifest.Name,
					"error", err)
			}
		}
	}
	return nil
}
