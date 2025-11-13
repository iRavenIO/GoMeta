package runtime

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/context"
	"github.com/kousha/gometa/internal/logger"
	"github.com/kousha/gometa/pkg/plugin"
)

// PluginRuntime extends the main Runtime to support plugins
type PluginRuntime struct {
	*Runtime
	pluginRegistry *plugin.Registry
	logger         logger.Logger
}

// NewPluginRuntime creates a new runtime with plugin support
func NewPluginRuntime(cfg *config.Config) *PluginRuntime {
	rt := NewRuntime(cfg)

	// Create a logger for the plugin registry
	log := logger.New(logger.Config{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
	})

	projectPath := cfg.Project.Root
	if projectPath == "" {
		projectPath = "."
	}

	return &PluginRuntime{
		Runtime:        rt,
		pluginRegistry: plugin.NewRegistry(projectPath, log),
		logger:         log,
	}
}

// RegisterPlugin registers a plugin with the runtime (DEPRECATED: Use RegisterPluginToRegistry instead)
// This method is kept for backwards compatibility but should not be used as it bypasses enable/disable logic
func (pr *PluginRuntime) RegisterPlugin(p plugin.Plugin) error {
	// Register as a module first
	if err := pr.RegisterModule(p); err != nil {
		return fmt.Errorf("failed to register plugin as module: %w", err)
	}

	// Register in plugin registry based on type
	if p.Type() == plugin.TypeBuiltIn {
		return pr.pluginRegistry.RegisterBuiltIn(p)
	}
	return pr.pluginRegistry.RegisterExternal(p)
}

// RegisterPluginToRegistry registers a plugin to the registry WITHOUT registering it as a module
// This allows the manifest loading to control which plugins get enabled/disabled
func (pr *PluginRuntime) RegisterPluginToRegistry(p plugin.Plugin) error {
	// Register in plugin registry based on type (but NOT as a module)
	if p.Type() == plugin.TypeBuiltIn {
		return pr.pluginRegistry.RegisterBuiltIn(p)
	}
	return pr.pluginRegistry.RegisterExternal(p)
}

// LoadPlugins loads all plugins from the manifest
func (pr *PluginRuntime) LoadPlugins() error {
	// Load the plugins manifest
	if err := pr.pluginRegistry.LoadManifest(); err != nil {
		// Silently continue if no manifest found
	}

	// Initialize all enabled plugins
	// Note: This would need proper context initialization in production
	// For now, we'll skip initialization that requires context

	return nil
}

// GetPlugin retrieves a plugin by name
func (pr *PluginRuntime) GetPlugin(name string) (plugin.Plugin, bool) {
	return pr.pluginRegistry.Get(name)
}

// GetEnabledPlugins returns all enabled plugins
func (pr *PluginRuntime) GetEnabledPlugins() []plugin.Plugin {
	return pr.pluginRegistry.GetEnabled()
}

// EnablePlugin enables a plugin
func (pr *PluginRuntime) EnablePlugin(name string) error {
	return pr.pluginRegistry.Enable(name)
}

// DisablePlugin disables a plugin
func (pr *PluginRuntime) DisablePlugin(name string) error {
	return pr.pluginRegistry.Disable(name)
}

// Execute runs the runtime with plugin support
func (pr *PluginRuntime) Execute(ctx *core.Context) error {
	// Note: Plugin registration as modules is now handled in compile_with_plugins.go
	// This ensures proper enable/disable logic based on the manifest

	// Execute the standard runtime
	return pr.Runtime.Run(ctx)
}

// ProcessPlugins runs the process method on all enabled plugins
func (pr *PluginRuntime) ProcessPlugins(ctx *context.Context) error {
	return pr.pluginRegistry.ProcessAll(ctx)
}

// ShutdownPlugins shuts down all plugins
func (pr *PluginRuntime) ShutdownPlugins(ctx *context.Context) error {
	return pr.pluginRegistry.ShutdownAll(ctx)
}

// InstallPlugin installs a new plugin from a repository
func (pr *PluginRuntime) InstallPlugin(pluginURL string, options plugin.GetOptions) error {
	loader := plugin.NewLoader(pr.pluginRegistry, pr.config.Project.Root, pr.logger)
	return loader.Get(pluginURL, options)
}

// UpdatePlugin updates an installed plugin
func (pr *PluginRuntime) UpdatePlugin(name string) error {
	loader := plugin.NewLoader(pr.pluginRegistry, pr.config.Project.Root, pr.logger)
	return loader.Update(name)
}

// RemovePlugin removes an external plugin
func (pr *PluginRuntime) RemovePlugin(name string) error {
	return pr.pluginRegistry.Remove(name)
}

// SyncPlugins syncs all plugins from the manifest
func (pr *PluginRuntime) SyncPlugins() error {
	loader := plugin.NewLoader(pr.pluginRegistry, pr.config.Project.Root, pr.logger)
	return loader.Sync()
}

// PluginAdapter wraps a plugin to work as a core.Module
type PluginAdapter struct {
	plugin plugin.Plugin
}

// NewPluginAdapter creates a new plugin adapter
func NewPluginAdapter(p plugin.Plugin) core.Module {
	return &PluginAdapter{plugin: p}
}

// Implement core.Module interface
func (pa *PluginAdapter) Name() string                        { return pa.plugin.Name() }
func (pa *PluginAdapter) DependsOn() []string                 { return pa.plugin.DependsOn() }
func (pa *PluginAdapter) Priority() int                       { return pa.plugin.Priority() }
func (pa *PluginAdapter) Init(ctx *context.Context) error     { return pa.plugin.Init(ctx) }
func (pa *PluginAdapter) Process(ctx *context.Context) error  { return pa.plugin.Process(ctx) }
func (pa *PluginAdapter) Shutdown(ctx *context.Context) error { return pa.plugin.Shutdown(ctx) }
